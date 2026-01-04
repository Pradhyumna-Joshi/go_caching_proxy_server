package cmd

import (
	"github.com/dev/go_proxy/algos"
	"github.com/dev/go_proxy/server"
	"github.com/spf13/cobra"
	"strings"
)

var (
	port      string
	originURL string
	capacity  int64
	strategy  string
	algo      algos.CacheAlgo
	rootCmd   = &cobra.Command{
		Use:   "caching-proxy --port <port> --origin <url> --capacity <cache capacity> --strategy <eviction starategy>",
		Short: "Initialize the proxy server",
		Long:  "Intialize the proxy server",
		Run: func(cmd *cobra.Command, args []string) {
			switch strings.ToLower(strategy) {
			case "lru":
				algo = &algos.LRU{
					CacheMap: make(map[string]*algos.Cache),
				}
			case "lfu":
				algo = &algos.LRU{
					CacheMap: make(map[string]*algos.Cache),
				}
			}
			server.Serve(port, originURL, capacity, algo)
		},
	}
)

func init() {
	rootCmd.Flags().StringVarP(&port, "port", "p", "3000", "port to run the server")
	rootCmd.Flags().StringVarP(&originURL, "origin", "o", "", "the origin server url")
	rootCmd.Flags().Int64VarP(&capacity, "capacity", "c", 5, "capacity/size of the cache")
	rootCmd.Flags().StringVarP(&strategy, "strategy", "s", "LRU", "eviction strategy")
}

func Execute() error {
	return rootCmd.Execute()
}
