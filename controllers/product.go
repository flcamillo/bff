package controllers

import (
	"bff/models"
	"encoding/json"
	"log/slog"
	"net/http"
)

// Definição de códigos de erro específicos para operações relacionadas a produtos.
const (
	ErrProductNotFound = "PRODUCT_NOT_FOUND"
)

// Valida os campos obrigatórios do produto e retorna um erro estruturado caso haja falhas de validação.
func (p *Controller) ValidateProduct(product *models.Product) *ErrorResponse {
	var fieldsErrors []FieldError
	if product.Code == "" {
		fieldsErrors = append(fieldsErrors, FieldError{
			Field:  "codigoProduto",
			Reason: ReasonMissingField,
		})
	}
	if product.Name == "" {
		fieldsErrors = append(fieldsErrors, FieldError{
			Field:  "nomeProduto",
			Reason: ReasonMissingField,
		})
	}
	if len(fieldsErrors) > 0 {
		return &ErrorResponse{
			Code:   ErrValidation,
			Fields: fieldsErrors,
		}
	}
	return nil
}

// Processa requisições para criação de um novo produto.
func (p *Controller) CreateProduct(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	product := &models.Product{}
	err := json.NewDecoder(r.Body).Decode(product)
	if err != nil {
		slog.ErrorContext(ctx, "failed to decode request body",
			slog.Any("error", err),
		)
		writeJSONResponse(w, http.StatusBadRequest, &ErrorResponse{
			Code:    ErrInvalidBodyFormat,
			Message: err.Error(),
		})
		return
	}
	errValidation := p.ValidateProduct(product)
	if errValidation != nil {
		slog.ErrorContext(ctx, "validation failed for product",
			slog.Any("error", errValidation),
		)
		writeJSONResponse(w, http.StatusBadRequest, errValidation)
		return
	}
	product, err = p.Services.CreateProduct(ctx, product)
	if err != nil {
		slog.ErrorContext(ctx, "failed to create product",
			slog.Any("error", err),
		)
		writeJSONResponse(w, http.StatusInternalServerError, &ErrorResponse{
			Code:    ErrInternal,
			Message: err.Error(),
		})
		return
	}
	writeJSONResponse(w, http.StatusCreated, product)
}

// Processa requisições para obtenção de um produto existente.
func (p *Controller) GetProduct(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := r.PathValue("id")
	if id == "" {
		slog.ErrorContext(ctx, "missing product id in query parameters")
		writeJSONResponse(w, http.StatusBadRequest, &ErrorResponse{
			Code: ErrMissingPathField,
			Fields: []FieldError{
				{
					Field:  "id",
					Reason: ReasonMissingField,
				},
			},
		})
		return
	}
	product, err := p.Services.GetProductById(ctx, id)
	if err != nil {
		slog.ErrorContext(ctx, "failed to get product by id",
			slog.Any("error", err),
			slog.Any("product_id", id),
		)
		writeJSONResponse(w, http.StatusInternalServerError, &ErrorResponse{
			Code:    ErrInternal,
			Message: err.Error(),
		})
		return
	}
	if product == nil {
		slog.InfoContext(ctx, "product not found",
			slog.Any("product_id", id),
		)
		writeJSONResponse(w, http.StatusNotFound, &ErrorResponse{
			Code: ErrProductNotFound,
		})
		return
	}
	writeJSONResponse(w, http.StatusOK, product)
}

// Processa requisições para atualização de um produto existente.
func (p *Controller) ChangeProduct(w http.ResponseWriter, r *http.Request) {
	ctx := r.Context()
	id := r.PathValue("id")
	if id == "" {
		slog.ErrorContext(ctx, "missing product id in query parameters")
		writeJSONResponse(w, http.StatusBadRequest, &ErrorResponse{
			Code: ErrMissingPathField,
			Fields: []FieldError{
				{
					Field:  "id",
					Reason: ReasonMissingField,
				},
			},
		})
		return
	}
	product := &models.Product{}
	err := json.NewDecoder(r.Body).Decode(product)
	if err != nil {
		slog.ErrorContext(ctx, "failed to decode request body",
			slog.Any("error", err),
		)
		writeJSONResponse(w, http.StatusBadRequest, &ErrorResponse{
			Code:    ErrInvalidBodyFormat,
			Message: err.Error(),
		})
		return
	}
	errValidation := p.ValidateProduct(product)
	if errValidation != nil {
		slog.ErrorContext(ctx, "validation failed for product",
			slog.Any("error", errValidation),
		)
		writeJSONResponse(w, http.StatusBadRequest, errValidation)
		return
	}
	product, err = p.Services.ChangeProduct(ctx, id, product)
	if err != nil {
		slog.ErrorContext(ctx, "failed to change product",
			slog.Any("error", err), slog.Any("product_id", id),
		)
		writeJSONResponse(w, http.StatusInternalServerError, &ErrorResponse{
			Code:    ErrInternal,
			Message: err.Error(),
		})
		return
	}
	if product == nil {
		slog.InfoContext(ctx, "product not found",
			slog.Any("product_id", id),
		)
		writeJSONResponse(w, http.StatusNotFound, &ErrorResponse{
			Code: ErrProductNotFound,
		})
		return
	}
	writeJSONResponse(w, http.StatusOK, product)
}
