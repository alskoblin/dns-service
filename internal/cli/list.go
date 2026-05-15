package cli

import (
	"fmt"

	"github.com/spf13/cobra"
)

func newListCommand(opts *Options) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "list",
		Short: "List all DNS servers",
		Example: `  dns-client list
  dns-client list --server http://localhost:8080`,
		RunE: func(cmd *cobra.Command, args []string) error {
			client := newClient(opts)

			res, err := client.List()
			if err != nil {
				return err
			}

			if len(res.Servers) == 0 {
				fmt.Fprintln(cmd.OutOrStdout(), "DNS servers list is empty")
				return nil
			}

			for _, server := range res.Servers {
				fmt.Fprintln(cmd.OutOrStdout(), server.IP)
			}

			return nil
		},
	}

	return cmd
}
