// LEVEL 2 - CHAPTER 7 - Concurrent Cache

package main

import (
	"fmt"
	"sync"
)

type user struct {
	Name string
}

type cache struct {
	users map[string]user
	mu sync.RWMutex
}

func newCache() *cache {
	return &cache{
		users: make(map[string]user),
	}
}

func (c *cache) Set(key string, value user) {
	c.mu.Lock()
	defer c.mu.Unlock()

	c.users[key] = value
}

func (c *cache) Get(key string) (user, bool) {
	c.mu.RLock()
	defer c.mu.RUnlock()

	val, ok := c.users[key]

	return val, ok
}

func (c *cache) Delete(key string) bool {
	c.mu.Lock()
	defer c.mu.Unlock()

	_, ok := c.users[key]

	if !ok {
		return false
	}

	delete(c.users, key)

	return true
}

func main() {
	var wg sync.WaitGroup
	
	c := newCache()
	
	goroutineDatas := map[string]user{
		"user:1": user{Name: "John"},
		"user:2": user{Name: "Jane"},
		"user:3": user{Name: "Jimmy"},
		"user:4": user{Name: "Jun"},
		"user:5": user{Name: "Jessica"},
	}
	
	iterateCount := 100
	
	wg.Add(len(goroutineDatas) * 3 * iterateCount)
	
	for i := 0; i < iterateCount; i++ {
		for key, val := range goroutineDatas {
			// writer
			go func(key string, val user) {
				defer wg.Done()

				c.Set(key, val)
			}(key, val)

			// reader
			go func(key string) {
				defer wg.Done()

				val, exists := c.Get(key)

				if !exists {
					return
				}

				fmt.Printf("%s: %s\n", key, val.Name)
			}(key)

			// delete
			go func(key string, val user) {
				defer wg.Done()

				if ok := c.Delete(key); ok {
					fmt.Printf(
						"%s with key %s has been deleted\n",
						val.Name,
						key,
					)
				}
			}(key, val)
		}
	}
	
	wg.Wait()
	
	fmt.Println("Goroutines done")
}
