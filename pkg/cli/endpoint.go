package cli

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/portctl/portctl/pkg/portainer"
	"github.com/spf13/cobra"
)

func newEndpointCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:     "endpoint",
		Aliases: []string{"env", "environment"},
		Short:   "Manage Portainer environments/endpoints",
	}

	cmd.AddCommand(newEndpointListCmd())
	return cmd
}

func newEndpointListCmd() *cobra.Command {
	var output string

	cmd := &cobra.Command{
		Use:   "ls",
		Short: "List endpoints/environments",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := clientFromActiveProfile()
			if err != nil {
				return err
			}

			api := portainer.New(client)
			endpoints, err := api.ListEndpoints()
			if err != nil {
				return err
			}

			switch output {
			case "json", "yaml", "raw":
				return writeFormatted(cmd, output, endpoints)
			default:
				tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
				fmt.Fprintln(tw, "ID\tNAME\tURL\tTYPE\tSTATUS")
				for _, ep := range endpoints {
					fmt.Fprintf(tw, "%d\t%s\t%s\t%d\t%d\n", ep.ID, ep.Name, ep.URL, ep.Type, ep.Status)
				}
				return tw.Flush()
			}
		},
	}

	cmd.Flags().StringVarP(&output, "output", "o", "table", "output format: table|json|yaml|raw")
	return cmd
}
