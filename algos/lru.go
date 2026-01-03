package algos

import (
	"fmt"
	"github.com/dev/go_proxy/models"
)

type Cache struct {
	Key  string
	Data models.CacheEntry
	prev *Cache
	next *Cache
}

var (
	head *Cache
	tail *Cache
)

func Init() {
	head = &Cache{
		"",
		models.CacheEntry{},
		nil,
		nil,
	}
	tail = &Cache{
		"",
		models.CacheEntry{},
		nil,
		nil,
	}
	head.next = tail
	tail.prev = head
}

func InsertAtHead(url string, entry models.CacheEntry) *Cache {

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

func DeleteFromTail() *Cache {
	deletedNode := tail.prev
	tail.prev.prev.next = tail
	tail.prev = tail.prev.prev
	return deletedNode
}

func DeleteEntry(entry *Cache) {
	entry.prev.next = entry.next
	entry.next.prev = entry.prev
}

func Display() {
	temp := head.next
	count := 0
	for temp != tail {
		count++
		temp = temp.next
	}
	fmt.Printf("\nDLL COUNT : %d", count)
}
