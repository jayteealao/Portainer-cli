package cli

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/portctl/portctl/pkg/portainer"
	"github.com/spf13/cobra"
)

func newStackCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "stack",
		Short: "Manage Portainer stacks",
	}

	cmd.AddCommand(newStackListCmd())
	return cmd
}

func newStackListCmd() *cobra.Command {
	var output string

	cmd := &cobra.Command{
		Use:   "ls",
		Short: "List stacks",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := clientFromActiveProfile()
			if err != nil {
				return err
			}

			api := portainer.New(client)
			stacks, err := api.ListStacks()
			if err != nil {
				return err
			}

			switch output {
			case "json", "yaml", "raw":
				return writeFormatted(cmd, output, stacks)
			default:
				tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
				fmt.Fprintln(tw, "ID\tNAME\tENDPOINT\tTYPE\tSTATUS")
				for _, s := range stacks {
					fmt.Fprintf(tw, "%d\t%s\t%d\t%d\t%d\n", s.ID, s.Name, s.EndpointID, s.Type, s.Status)
				}
				return tw.Flush()
			}
		},
	}

	cmd.Flags().StringVarP(&output, "output", "o", "table", "output format: table|json|yaml|raw")
	return cmd
}
