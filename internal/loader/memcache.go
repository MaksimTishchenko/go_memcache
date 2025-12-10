package loader

import (
	"fmt"
	"log"
	"sync"

	"github.com/bradfitz/gomemcache/memcache"
)

// Клиенты memcached для каждого типа устройства
var memcClients = map[string]*memcache.Client{}
var mu sync.RWMutex

// Инициализация клиентов — по одному адресу на тип
func InitMemcacheClients(servers map[string]string) error {
	mu.Lock()
	defer mu.Unlock()
	for devType, addr := range servers {
		if addr == "" {
			return fmt.Errorf("empty memcached address for %s", devType)
		}
		memcClients[devType] = memcache.New(addr)
	}
	return nil
}

// Установка значения в memcached
func InsertToMemcache(devType, devID string, value []byte, dry bool) error {
	mu.RLock()
	client, ok := memcClients[devType]
	mu.RUnlock()

	if !ok {
		return fmt.Errorf("unknown device type: %s", devType)
	}

	key := fmt.Sprintf("%s:%s", devType, devID)

	if dry {
		log.Printf("[DRY RUN] %s => %d bytes", key, len(value))
		return nil
	}

	err := client.Set(&memcache.Item{Key: key, Value: value})
	if err != nil {
		return fmt.Errorf("failed to insert %s: %w", key, err)
	}

	return nil
}
