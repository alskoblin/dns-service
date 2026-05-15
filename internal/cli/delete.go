package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newDeleteCommand(opts *Options) *cobra.Command {
	var ip string

	cmd := &cobra.Command{
		Use:   "delete",
		Short: "Delete DNS server",
		Example: `  dns-client delete --ip 1.1.1.1
  dns-client delete --ip 8.8.8.8 --server http://localhost:8080`,
		RunE: func(cmd *cobra.Command, args []string) error {
			if ip == "" {
				return printErr("ip is required")
			}

			client := newClient(opts)

			res, err := client.Delete(ip)
			if err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "DNS server deleted: %s\n", res.IP)
			return nil
		},
	}

	cmd.Flags().StringVar(&ip, "ip", "", "DNS server IP address")

	return cmd
}
