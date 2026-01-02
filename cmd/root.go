package cmd

import (
	"fmt"

	"github.com/dev/go_proxy/server"
	"github.com/spf13/cobra"
)

var (
	port      string
	originURL string
	rootCmd   = &cobra.Command{
		Use:   "caching-proxy --port --origin",
		Short: "Initialize the proxy server",
		Long:  "Intialize the proxy server",
		Run: func(cmd *cobra.Command, args []string) {
			fmt.Println(port)
			fmt.Println(originURL)
			server.Serve(port, originURL)
		},
	}
)

func init() {
	rootCmd.Flags().StringVarP(&port, "port", "p", "3000", "port to run the server")
	rootCmd.Flags().StringVarP(&originURL, "origin", "o", "", "the origin server")
}

func Execute() error {
	return rootCmd.Execute()
}
