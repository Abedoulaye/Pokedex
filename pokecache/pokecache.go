package pokecache

import (
	"sync"
	"time"
)

type Response struct {
	Count    int
	Next     string
	Previous string
	Results  []struct {
		Name string
		Url  string
	}
}

type cacheEntry struct {
	createdAt time.Time
	val       Response
}

type Cache struct {
	data map[string]cacheEntry
	mux  sync.Mutex
}

func NewCache(interval time.Duration) *Cache {
	res := &Cache{
		data: make(map[string]cacheEntry),
	}

	go func() {
		ticker := time.NewTicker(interval)
		defer ticker.Stop()

		for range ticker.C {
			res.mux.Lock()
			for key, cacheStruct := range res.data {
				if time.Since(cacheStruct.createdAt) > interval {
					delete(res.data, key)
				}
			}
			res.mux.Unlock()
		}
	}()

	return res
}

func (c *Cache) Add(key string, val Response) {
	c.mux.Lock()
	defer c.mux.Unlock()
	c.data[key] = cacheEntry{
		createdAt: time.Now(),
		val:       val,
	}
}

func (c *Cache) Get(key string) (Response, bool) {
	c.mux.Lock()
	defer c.mux.Unlock()
	v, ok := c.data[key]
	if !ok {
		return Response{}, false
	} else {
		return v.val, true
	}

}
