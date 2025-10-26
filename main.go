package main

import (
    "fmt"
    "sync"
    "time"
)

type Cache struct {
    mu    sync.RWMutex
    items map[string]*Item
}

type Item struct {
    Value      interface{}
    Expiration int64
}

func NewCache() *Cache {
    return &Cache{
        items: make(map[string]*Item),
    }
}

func (c *Cache) Set(key string, value interface{}, duration time.Duration) {
    c.mu.Lock()
    defer c.mu.Unlock()
    
    var expiration int64
    if duration > 0 {
        expiration = time.Now().Add(duration).UnixNano()
    }
    
    c.items[key] = &Item{
        Value:      value,
        Expiration: expiration,
    }
}

func (c *Cache) Get(key string) (interface{}, bool) {
    c.mu.RLock()
    defer c.mu.RUnlock()
    
    item, found := c.items[key]
    if !found {
        return nil, false
    }
    
    if item.Expiration > 0 && time.Now().UnixNano() > item.Expiration {
        return nil, false
    }
    
    return item.Value, true
}

func (c *Cache) Delete(key string) {
    c.mu.Lock()
    defer c.mu.Unlock()
    delete(c.items, key)
}

func (c *Cache) Cleanup() {
    c.mu.Lock()
    defer c.mu.Unlock()
    
    now := time.Now().UnixNano()
    for key, item := range c.items {
        if item.Expiration > 0 && now > item.Expiration {
            delete(c.items, key)
        }
    }
}

func main() {
    cache := NewCache()
    var wg sync.WaitGroup
    
    // Записываем значения
    for i := 0; i < 10; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            key := fmt.Sprintf("key%d", id)
            cache.Set(key, fmt.Sprintf("value%d", id), 5*time.Minute)
            fmt.Printf("Set %s\n", key)
        }(i)
    }
    
    // Читаем значения
    for i := 0; i < 15; i++ {
        wg.Add(1)
        go func(id int) {
            defer wg.Done()
            key := fmt.Sprintf("key%d", id%10)
            if value, found := cache.Get(key); found {
                fmt.Printf("Get %s = %s\n", key, value)
            } else {
                fmt.Printf("Get %s = not found\n", key)
            }
        }(i)
    }
    
    wg.Wait()
}