package controllers

import "net/http"

// Processa requisições para checagem de saúde da aplicação.
func (p *Controller) Health(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	w.Write([]byte("OK"))
}
