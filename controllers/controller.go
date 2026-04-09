package controllers

import (
	"bff/services"
	"encoding/json"
	"net/http"

	"go.opentelemetry.io/otel"
)

// Tracer padrão para os controladores.
var defaultTracer = otel.Tracer("controllers")

// Controller é a estrutura base para os controladores da aplicação.
type Controller struct {
	Services *services.Service
}

// Função utilitária para escrever respostas JSON.
func writeJSONResponse(w http.ResponseWriter, statusCode int, data any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(statusCode)
	json.NewEncoder(w).Encode(data)
}
