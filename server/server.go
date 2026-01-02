package server

import (
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strings"
)

var base_url string
var path_url string
var cache = make(map[string]any)

func Serve(port, origin string) {
	base_url = origin
	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		response := make(map[string]any)
		path := strings.Split(r.URL.Path, "/")
		path_url = strings.Join(path[1:], "/")
		if len(r.URL.Path) == 1 {
			json.NewEncoder(w).Encode("Welcome to caching proxy server")
			return
		} else {
			url := base_url + "/" + path_url
			fmt.Println(url)
			if _, ok := cache[url]; !ok {
				resp, err := http.Get(url)
				if err != nil {
					http.Error(w, "Something went wrong!!", http.StatusInternalServerError)
					return
				}

				err = json.NewDecoder(resp.Body).Decode(&response)
				if err != nil {
					http.Error(w, "Something went wrong!!", http.StatusInternalServerError)
					return
				}
				cache[url] = response
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("X-Cache", "MISS")
				json.NewEncoder(w).Encode(response)
			} else {
				fmt.Println("FROM cache")
				w.Header().Set("Content-Type", "application/json")
				w.Header().Set("X-Cache", "HIT")
				json.NewEncoder(w).Encode(cache[url])
			}
		}

	})
	fmt.Printf("Caching server running on port %s\n", port)

	log.Fatal(http.ListenAndServe(":"+port, nil))

}
