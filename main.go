package main

import (
	"bff/services"
	"context"
	"crypto/tls"
	"fmt"
	"log/slog"
	"net/http"
	"os"
	"os/signal"
	"strconv"
	"sync"
	"syscall"
	"time"

	"github.com/aws/aws-sdk-go-v2/config"
	"go.opentelemetry.io/contrib/bridges/otelslog"
	"go.opentelemetry.io/contrib/instrumentation/github.com/aws/aws-sdk-go-v2/otelaws"
	"go.opentelemetry.io/contrib/instrumentation/net/http/otelhttp"
	"go.opentelemetry.io/contrib/instrumentation/runtime"
)

// Esta aplicação receberá chamadas do API Gateway para processar eventos
// de transmissão de arquivos.
// A aplicação esta instrumentada com OpenTelemetry para coletar métricas,
// traces e logs dos componentes envolidos.
// Para que a telemetria seja coletada corretamente é esperado que seja
// informado via variável de ambiente o nome do serviço OTEL_SERVICE_NAME.
// Para configurar a aplicação também são esperadas as seguintes variáveis
// de ambiente:
// - STS_SERVER_URL: URL do servidor de autenticação STS.
// - LISTENING_PORT: Porta onde a aplicação irá escutar as requisições HTTP
// do API Gateway. O valor padrão é 9000 caso a variável de ambiente não seja
// informada.

var (
	// encerramento do OTel SDK
	otelShutdown func(ctx context.Context) error
	// Porta onde a aplicação irá escutar as requisições HTTP
	// do API Gateway.
	listeningPort int
	// Client HTTP para executar as chamadas de API.
	httpService services.HttpService
	// Serviço de cache para armazenar os resultados das chamadas de API.
	cacheService services.CacheService
	// URL do servidor de autenticação.
	tokenServiceUrl string
	// Serviço de token para obter as credenciais temporárias.
	tokenService services.TokenService
)

// Inicializa recursos essenciais da aplicação.
func init() {
	var err error
	ctx := context.Background()
	// agenda uma função para encerrar a aplicação e a telemetria caso ocorra qualquer erro
	defer func() {
		if err != nil {
			if otelShutdown != nil {
				err = otelShutdown(ctx)
				if err != nil {
					fmt.Printf("failed to shutdown OTel SDK, %s", err)
				}
			}
			os.Exit(1)
		}
	}()
	// inicializa o log padrão
	slog.SetDefault(otelslog.NewLogger(os.Getenv("OTEL_SERVICE_NAME")))
	// inicializa a telemetria
	otelShutdown, err = setupOTelSDK(context.Background())
	if err != nil {
		fmt.Printf("failed to setup OTel SDK, %s\n", err)
		return
	}
	// coleta metricas de runtime
	err = runtime.Start(runtime.WithMinimumReadMemStatsInterval(time.Second))
	if err != nil {
		slog.Error("failed to setup runtime metrics",
			slog.Any("error", err),
		)
		return
	}
	// inicializa as configurações da aplicação
	validateServerCertificate := os.Getenv("VALIDATE_SERVER_CERTIFICATE") == "true"
	tokenServiceUrl = os.Getenv("TOKEN_SERVICE_URL")
	if tokenServiceUrl == "" {
		err = fmt.Errorf("TOKEN_SERVICE_URL environment variable is not set")
		slog.Error(err.Error())
		return
	}
	listeningPort = 9000
	if value := os.Getenv("LISTENING_PORT"); value != "" {
		n, err := strconv.Atoi(value)
		if err != nil {
			slog.Error("LISTENING_PORT value is invalid",
				slog.String("LISTENING_PORT", value),
				slog.Any("error", err),
			)
			return
		}
		listeningPort = n
	}
	// inicializa o sdk da AWS
	sdkConfig, err := config.LoadDefaultConfig(context.Background())
	if err != nil {
		slog.Error("failed to load AWS SDK config",
			slog.Any("error", err),
		)
		return
	}
	otelaws.AppendMiddlewares(&sdkConfig.APIOptions)
	// inicializa o client HTTP para executar as chamadas de API.
	httpService = &http.Client{
		Transport: otelhttp.NewTransport(
			&http.Transport{
				TLSHandshakeTimeout: 10 * time.Second,
				IdleConnTimeout:     60 * time.Second,
				TLSClientConfig: &tls.Config{
					InsecureSkipVerify: !validateServerCertificate,
				},
			},
		),
	}
}

// Função principal.
func main() {
	// deve inicializar um context com cancelamento para receber sinais de término
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()
	// exibe o resumo dos parametros recebidos
	slog.InfoContext(ctx, fmt.Sprintf("using token service url: %s", tokenServiceUrl))
	slog.InfoContext(ctx, fmt.Sprintf("using listening port: %d", listeningPort))
	// inicia o processo de consumo e processamento de mensagens
	errChan := make(chan error, 1)
	api := NewApi(&ApiConfig{
		ListeningPort: listeningPort,
	})
	wg := sync.WaitGroup{}
	wg.Go(func() {
		errChan <- api.Run(ctx)
	})
	// aguarda o sinal de término
	select {
	case <-ctx.Done():
		slog.WarnContext(ctx, "received shutdown signal")
	case err := <-errChan:
		if err != nil {
			slog.ErrorContext(ctx, "API stopped",
				slog.Any("error", err),
			)
		}
	}
	wg.Wait()
	// encerra a telemetria
	err := otelShutdown(context.Background())
	if err != nil {
		fmt.Printf("failed to shutdown OTel SDK, %s\n", err)
	}
}
