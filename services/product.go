package services

import (
	"bff/models"
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/google/uuid"
)

// Gera a chave de cache para um produto específico.
func (p *Service) ProductCacheKey(id string) string {
	return fmt.Sprintf("product_%s", id)
}

// Cria um produto.
func (p *Service) CreateProduct(ctx context.Context, product *models.Product) (*models.Product, error) {
	product.Id = uuid.NewString()
	product.Created = time.Now()
	product.CriatedBy = "admin"
	data, err := json.Marshal(product)
	if err != nil {
		return nil, err
	}
	p.Cache.Set(ctx, p.ProductCacheKey(product.Id), data, 0)
	return product, nil
}

// Obtém um produto por ID.
func (p *Service) GetProductById(ctx context.Context, id string) (*models.Product, error) {
	fallback := func(ctx context.Context) (value []byte, expiration time.Duration, err error) {
		return nil, 0, err
	}
	data, err := p.Cache.Get(ctx, p.ProductCacheKey(id), fallback)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, nil
	}
	result := &models.Product{}
	err = json.Unmarshal(data, result)
	if err != nil {
		return nil, err
	}
	return result, nil
}

// Atualiza um produto existente.
func (p *Service) ChangeProduct(ctx context.Context, id string, product *models.Product) (*models.Product, error) {
	fallback := func(ctx context.Context) (value []byte, expiration time.Duration, err error) {
		return nil, 0, err
	}
	data, err := p.Cache.Get(ctx, p.ProductCacheKey(id), fallback)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, nil
	}
	result := &models.Product{}
	err = json.Unmarshal(data, result)
	if err != nil {
		return nil, err
	}
	return result, nil
}
