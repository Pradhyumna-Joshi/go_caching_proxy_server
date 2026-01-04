package server

import (
	"encoding/json"
	"fmt"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"
	"time"

	"github.com/dev/go_proxy/algos"
	"github.com/dev/go_proxy/models"
)

var (
	client = &http.Client{
		Timeout: 5 * time.Second,
	}
)

const TTL = 60 * 2 * time.Second // default TTL => 2 mins

func filterHeader(header string) bool {
	switch strings.ToLower(header) {
	case "connection", "keep-alive", "proxy-authenticate", "proxy-authorization", "te", "transfer-encoding", "upgrade":
		return true
	}
	return false
}

func Serve(port, origin string, capacity int64, algo algos.CacheAlgo) {
	// init algos

	algo.Init()

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path == "/" {
			json.NewEncoder(w).Encode("Welcome to caching proxy server")
			return
		}

		path := strings.TrimPrefix(r.URL.Path, "/")
		url := origin + "/" + path

		// get from cache
		result, ok := algo.Get(url)

		//cache hit

		if ok {
			for k, v := range result.Headers {
				if !filterHeader(k) {
					w.Header()[k] = v
				}
			}
			algo.Display()
			w.Header().Set("X-Cache", "HIT")
			w.WriteHeader(result.StatusCode)
			w.Write(result.Data)
			return
		}

		// cache miss

		resp, err := client.Get(url)
		if err != nil {
			http.Error(w, "Something went wrong!!", http.StatusInternalServerError)
			return
		}

		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			http.Error(w, "Something went wrong!!", http.StatusInternalServerError)
			return
		}

		headers := make(map[string][]string)
		ttl := TTL
		for k, v := range resp.Header {

			if !filterHeader(k) {
				headers[k] = append([]string(nil), v...)
			}

			if strings.EqualFold(k, "Cache-Control") {
				str := strings.Join(v, ",")
				cc := strings.Split(str, ",")
				for _, value := range cc {

					value = strings.TrimSpace(value)

					if value == "no-store" {
						ttl = 0
						break
					}

					if strings.HasPrefix(value, "max-age=") {
						seconds := strings.TrimPrefix(value, "max-age=")
						sec, err := strconv.Atoi(seconds)
						if err == nil {
							ttl = time.Duration(sec) * time.Second
						}
					}

				}
			}
		}

		if ttl != 0 {
			// put into cache
			newEntry := models.CacheEntry{
				StatusCode: resp.StatusCode,
				Data:       body,
				ExpiresAt:  time.Now().Add(ttl),
				Headers:    headers,
			}
			algo.Set(url, newEntry, capacity)
		}

		for k, v := range resp.Header {
			w.Header()[k] = v
		}
		algo.Display()
		w.Header().Set("X-Cache", "MISS")
		w.WriteHeader(resp.StatusCode)
		w.Write(body)
	})
	fmt.Printf("Caching server running on port %s\n", port)
	log.Fatal(http.ListenAndServe(":"+port, nil))

}
