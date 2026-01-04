package algos

import (
	"fmt"
	"github.com/dev/go_proxy/models"
	"sync"
	"time"
)

type Cache struct {
	Key  string
	Data models.CacheEntry
	prev *Cache
	next *Cache
}

type LRU struct {
	CacheMap map[string]*Cache
	head     *Cache
	tail     *Cache
	m        sync.RWMutex
}

// interface methods

func (l *LRU) Get(url string) (models.CacheEntry, bool) {

	l.m.Lock()
	entry, ok := l.CacheMap[url]

	if ok {
		if cachedData := entry.Data; time.Now().Before(cachedData.ExpiresAt) {
			fmt.Println("\nFROM cache")
			l.deleteEntry(entry)
			newEntry := l.insertAtHead(url, entry.Data)
			l.m.Lock()
			l.CacheMap[url] = newEntry
			l.m.Unlock()
			return cachedData, true
		}
		l.m.Lock()
		l.deleteEntry(entry)
		delete(l.CacheMap, url)
		l.m.Unlock()
	}
	l.m.Unlock()
	return models.CacheEntry{}, false
}

func (l *LRU) Set(url string, entry models.CacheEntry, capacity int64) {

	l.m.Lock()
	if int64(len(l.CacheMap)) >= capacity {
		if l.tail.prev != l.head {
			deletedNode := l.deleteFromTail()
			delete(l.CacheMap, deletedNode.Key)
		}

	}

	newNode := l.insertAtHead(url, entry)
	l.CacheMap[url] = newNode
	l.m.Unlock()
}

func (l *LRU) Init() {
	l.head = &Cache{
		"",
		models.CacheEntry{},
		nil,
		nil,
	}
	l.tail = &Cache{
		"",
		models.CacheEntry{},
		nil,
		nil,
	}
	l.head.next = l.tail
	l.tail.prev = l.head
}

func (l *LRU) Display() {
	temp := l.head.next
	count := 0
	for temp != l.tail {
		count++
		temp = temp.next
	}
	fmt.Printf("\nDLL COUNT : %d", count)
}

// helpers
func (l *LRU) insertAtHead(url string, entry models.CacheEntry) *Cache {

	head := l.head
	tail := l.tail

	newNode := &Cache{
		Key:  url,
		Data: entry,
		prev: nil,
		next: nil,
	}
	newNode.prev = head
	newNode.next = head.next
	if head.next != tail {
		head.next.prev = newNode
	}
	if tail.prev == head {
		tail.prev = newNode
	}
	head.next = newNode
	return newNode
}

func (l *LRU) deleteFromTail() *Cache {
	tail := l.tail
	deletedNode := tail.prev
	tail.prev.prev.next = tail
	tail.prev = tail.prev.prev
	return deletedNode
}

func (l *LRU) deleteEntry(entry *Cache) {
	entry.prev.next = entry.next
	entry.next.prev = entry.prev
}
