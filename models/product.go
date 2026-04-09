package models

import (
	"time"
)

// Estrutura do produto.
type Product struct {
	Id          string    `json:"id,omitempty"`
	Code        string    `json:"codigoProduto"`
	Name        string    `json:"nomeProduto"`
	Description string    `json:"descricaoProduto"`
	Active      bool      `json:"ativo"`
	Created     time.Time `json:"dataCriacao,omitzero"`
	CriatedBy   string    `json:"usuarioCriacao,omitempty"`
	Updated     time.Time `json:"dataAtualizacao,omitzero"`
	UpdatedBy   string    `json:"usuarioAtualizacao,omitempty"`
}
