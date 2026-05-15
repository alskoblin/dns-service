package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newAddCommand(opts *Options) *cobra.Command {
	var ip string

	cmd := &cobra.Command{
		Use:   "add",
		Short: "Add DNS server",
		Example: `  dns-client add --ip 1.1.1.1
  dns-client add --ip 8.8.8.8 --server http://localhost:8080`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if ip == "" {
				return printErr("ip is required")
			}

			client := newClient(opts)

			res, err := client.Add(ip)
			if err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "DNS server added: %s\n", res.IP)
			return nil
		},
	}

	cmd.Flags().StringVar(&ip, "ip", "", "DNS server IP address")

	return cmd
}
