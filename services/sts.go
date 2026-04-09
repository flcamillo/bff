package services

import (
	"context"
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Estrutura da resposta do STS.
type StsResponse struct {
	Token      string `json:"access_token"`
	Type       string `json:"token_type"`
	Expiration int    `json:"expires_in"`
}

// Configurações para inicialização do STS.
type StsConfig struct {
	// Identificador do cliente para autenticação.
	ClientId string
	// Segredo do cliente para autenticação.
	ClientSecret string
	// URL do servidor de autenticação.
	ServerUrl string
	// Client HTTP para executar as chamadas de API.
	HttpService HttpService
	// Serviço de cache para armazenar os resultados das chamadas de API.
	cacheService CacheService
}

// Define a estrutura para o processo responsável por obter as credenciais temporárias
type Sts struct {
	// Configurações gerais.
	config *StsConfig
}

// Construtor para a estrutura STS, recebendo as configurações necessárias.
func NewSts(config *StsConfig) *Sts {
	return &Sts{
		config: config,
	}
}

// Método para obter as credenciais temporárias, utilizando as configurações fornecidas.
func (p *Sts) GetToken(ctx context.Context) (string, error) {
	// define a função de fallback para obter o token caso ele não exista no
	// cache ou tenha expirado
	fallback := func(ctx context.Context) (value []byte, expiration time.Duration, err error) {
		payload := strings.NewReader("grant_type=client_credentials")
		request, err := http.NewRequestWithContext(ctx, http.MethodPost, p.config.ServerUrl, payload)
		if err != nil {
			return nil, 0, err
		}
		request.Header.Add("Content-Type", "application/x-www-form-urlencoded")
		request.Header.Add("Accept", "application/json")
		response, err := p.config.HttpService.Do(request)
		if err != nil {
			return nil, 0, err
		}
		defer response.Body.Close()
		if response.StatusCode != http.StatusOK {
			return nil, 0, fmt.Errorf("failed to obtain token, status code: %d", response.StatusCode)
		}
		var stsResponse StsResponse
		err = json.NewDecoder(response.Body).Decode(&stsResponse)
		if err != nil {
			return nil, 0, err
		}
		if stsResponse.Token == "" {
			return nil, 0, fmt.Errorf("failed to obtain token, empty token received")
		}
		expiration = time.Duration(stsResponse.Expiration) * time.Second
		return []byte(stsResponse.Token), expiration, nil
	}
	// recupera ou gera novas credenciais
	token, err := p.config.cacheService.Get(ctx, "sts_token", fallback)
	if err == nil && token != nil {
		return string(token), nil
	}
	return "", err
}
