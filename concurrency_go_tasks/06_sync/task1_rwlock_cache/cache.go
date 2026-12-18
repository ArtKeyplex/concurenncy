package cache

import "sync"

// Cache представляет потокобезопасный кэш.
type Cache struct {
	mu   sync.RWMutex
	data map[string]interface{}
}

// New создает новый кэш.
func New() *Cache {
	return &Cache{
		// Обязательно инициализируем мапу, иначе при записи будет паника
		data: make(map[string]interface{}),
	}
}

// Set сохраняет значение по ключу.
func (c *Cache) Set(key string, value interface{}) {
	// Блокируем на запись
	c.mu.Lock()
	defer c.mu.Unlock()

	c.data[key] = value
}

// Get возвращает значение по ключу и признак его наличия.
func (c *Cache) Get(key string) (interface{}, bool) {
	// Блокируем на чтение (RLock позволяет читать нескольким горутинам одновременно)
	c.mu.RLock()
	defer c.mu.RUnlock()

	val, ok := c.data[key]
	return val, ok
}
