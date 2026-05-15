package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newGetCommand(opts *Options) *cobra.Command {
	var ip string

	cmd := &cobra.Command{
		Use:   "get",
		Short: "Get DNS server by IP",
		Example: `  dns-client get --ip 1.1.1.1
  dns-client get --ip 8.8.8.8 --server http://localhost:8080`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if ip == "" {
				return printErr("ip is required")
			}

			client := newClient(opts)

			res, err := client.Get(ip)
			if err != nil {
				return err
			}

			fmt.Fprintln(cmd.OutOrStdout(), res.IP)
			return nil
		},
	}

	cmd.Flags().StringVar(&ip, "ip", "", "DNS server IP address")

	return cmd
}
