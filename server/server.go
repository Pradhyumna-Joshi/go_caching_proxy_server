package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
	"sync"
)

var (
	cache = make(map[string]any)
	m     sync.RWMutex
)

func Serve(port, origin string) {
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {

		if r.URL.Path == "/" {
			json.NewEncoder(w).Encode("Welcome to caching proxy server")
			return
		}

		path := strings.TrimPrefix(r.URL.Path, "/")
		url := origin + "/" + path

		m.RLock()
		cached, ok := cache[url]
		m.RUnlock()

		if ok {
			fmt.Println("FROM cache")
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("X-Cache", "HIT")
			json.NewEncoder(w).Encode(cached)
			return
		}

		resp, err := http.Get(url)
		if err != nil {
			http.Error(w, "Something went wrong!!", http.StatusInternalServerError)
			return
		}

		defer resp.Body.Close()

		response := make(map[string]any)
		err = json.NewDecoder(resp.Body).Decode(&response)
		if err != nil {
			http.Error(w, "Invalid Json!!", http.StatusInternalServerError)
			return
		}

		m.Lock()
		cache[url] = response
		m.Unlock()

		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("X-Cache", "MISS")
		json.NewEncoder(w).Encode(response)

	})
	fmt.Printf("Caching server running on port %s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))

}
