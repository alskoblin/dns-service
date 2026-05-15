package cli

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

const defaultBaseURL = "http://localhost:8080"

type Options struct {
	ServerURL string
}

func NewRootCommand() *cobra.Command {
	opts := &Options{}

	cmd := &cobra.Command{
		Use:   "dns-client",
		Short: "CLI client for DNS service",
		Long:  "CLI client for managing DNS servers through DNS service REST API.",
		Run: func(cmd *cobra.Command, args []string) {
			_ = cmd.Help()
		},
	}

	cmd.PersistentFlags().StringVar(
		&opts.ServerURL,
		"server",
		defaultBaseURL,
		"DNS service server URL",
	)

	cmd.AddCommand(newAddCommand(opts))
	cmd.AddCommand(newDeleteCommand(opts))
	cmd.AddCommand(newGetCommand(opts))
	cmd.AddCommand(newListCommand(opts))

	cmd.SetOut(os.Stdout)
	cmd.SetErr(os.Stderr)

	cmd.SilenceUsage = true
	cmd.SilenceErrors = true

	return cmd
}

func newClient(opts *Options) *APIClient {
	return NewAPIClient(opts.ServerURL)
}

func printErr(format string, args ...any) error {
	return fmt.Errorf(format, args...)
}
