package cmd

import (
	"github.com/dev/go_proxy/server"
	"github.com/spf13/cobra"
)

var (
	port      string
	originURL string
	capacity  int64
	rootCmd   = &cobra.Command{
		Use:   "caching-proxy --port <port> --origin <url>",
		Short: "Initialize the proxy server",
		Long:  "Intialize the proxy server",
		Run: func(cmd *cobra.Command, args []string) {
			server.Serve(port, originURL, capacity)
		},
	}
)

func init() {
	rootCmd.Flags().StringVarP(&port, "port", "p", "3000", "port to run the server")
	rootCmd.Flags().StringVarP(&originURL, "origin", "o", "", "the origin server url")
	rootCmd.Flags().Int64VarP(&capacity, "capacity", "c", 5, "capacity/size of the cache")
}

func Execute() error {
	return rootCmd.Execute()
}
