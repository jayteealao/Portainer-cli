package cli

import (
	"github.com/portctl/portctl/pkg/cli/output"
	"github.com/spf13/cobra"
)

func writeFormatted(cmd *cobra.Command, format string, data any) error {
	f := output.New(format)
	return f.FormatObject(cmd.OutOrStdout(), data)
}
