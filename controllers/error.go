package controllers

// Definição de códigos de erro genéricos para a aplicação.
const (
	ErrTimeout           = "TIMEOUT"
	ErrInternal          = "INTERNAL_ERROR"
	ErrValidation        = "VALIDATION_ERROR"
	ErrMissingPathField  = "MISSING_PATH_FIELD"
	ErrInvalidBodyFormat = "INVALID_BODY_FORMAT"
)

// Definição de códigos de razão para erros de validação de campos.
const (
	ReasonInvalidFormat = "INVALID_FORMAT"
	ReasonInvalidValue  = "INVALID_VALUE"
	ReasonMissingField  = "MISSING_FIELD"
)

// Estrutura para representar um erro de validação de campo.
type FieldError struct {
	Field  string `json:"field"`
	Reason string `json:"reason"`
}

// Estrutura para representar a resposta de erro em formato JSON.
type ErrorResponse struct {
	Code    string       `json:"code"`
	Message string       `json:"message,omitempty"`
	Fields  []FieldError `json:"fields,omitempty"`
}
