package services

import (
	"context"
	"sync"
	"time"
)

// Estrutura de configuração do cache.
type CacheConfig struct {
	// Tempo de expiração dos dados em cache.
	Expiration time.Duration
}

// Estrutura para armazenar o dado em cache.
type CacheEntry struct {
	Value   []byte
	Expires time.Time
}

// Estrutura do cache.
type Cache struct {
	mu     sync.Mutex
	config *CacheConfig
	values map[string]*CacheEntry
}

// Cria uma nova instância do cache.
func NewCache(config *CacheConfig) *Cache {
	if config == nil {
		config = &CacheConfig{
			Expiration: 5 * time.Minute,
		}
	}
	return &Cache{
		config: config,
		values: make(map[string]*CacheEntry),
	}
}

// Limpa o cache, removendo todos os valores armazenados.
func (c *Cache) Clear(ctx context.Context) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.values = make(map[string]*CacheEntry)
}

// Retorna um valor do cache, ou executa a função de fallback para obter o
// value caso ele não exista no cache.
func (c *Cache) Get(ctx context.Context, key string, fallback func(ctx context.Context) (value []byte, expiration time.Duration, err error)) (value []byte, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	// busca a chave no cache
	entry, exists := c.values[key]
	if exists {
		if time.Now().Before(entry.Expires) {
			return entry.Value, nil
		}
		// remove o valor expirado do cache
		delete(c.values, key)
	}
	// se não encontrar ou estiver expirado, executa a função de fallback
	// para obter o valor
	data, expiration, err := fallback(ctx)
	if err != nil {
		return nil, err
	}
	if data == nil {
		return nil, nil
	}
	c.values[key] = &CacheEntry{
		Value:   data,
		Expires: time.Now().Add(expiration),
	}
	return data, nil
}

// Adiciona um valor ao cache com a chave especificada e o tempo de expiração
// opcional.
func (c *Cache) Set(ctx context.Context, key string, value []byte, expiration time.Duration) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	if expiration <= 0 {
		expiration = c.config.Expiration
	}
	c.values[key] = &CacheEntry{
		Value:   value,
		Expires: time.Now().Add(expiration),
	}
	return nil
}

// Adiciona um valor ao cache com a chave especificada apenas se ele não existir.
func (c *Cache) SetX(ctx context.Context, key string, value []byte, expiration time.Duration) (success bool, err error) {
	c.mu.Lock()
	defer c.mu.Unlock()
	entry, exists := c.values[key]
	if exists {
		if time.Now().Before(entry.Expires) {
			return false, nil
		}
		// remove o valor expirado do cache
		delete(c.values, key)
	}
	// se não encontrar ou estiver expirado, adiciona o valor ao cache
	if expiration <= 0 {
		expiration = c.config.Expiration
	}
	c.values[key] = &CacheEntry{
		Value:   value,
		Expires: time.Now().Add(expiration),
	}
	return true, nil
}

// Remove um valor do cache com a chave especificada.
func (c *Cache) Delete(ctx context.Context, key string) error {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.values, key)
	return nil
}
