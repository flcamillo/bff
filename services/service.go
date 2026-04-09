package services

import "go.opentelemetry.io/otel"

// Tracer padrão para os serviços.
var defaultTracer = otel.Tracer("services")

// Service é a estrutura base para os serviços da aplicação.
type Service struct {
	Cache CacheService
}
