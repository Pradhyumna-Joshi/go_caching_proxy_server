package algos

import "github.com/dev/go_proxy/models"

type CacheAlgo interface {
	Init()
	Get(url string) (models.CacheEntry, bool)
	Set(url string, entry models.CacheEntry, capacity int64)
	Display()
}
