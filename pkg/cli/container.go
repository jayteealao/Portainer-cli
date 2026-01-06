package cli

import (
	"fmt"
	"os"
	"text/tabwriter"

	"github.com/portctl/portctl/pkg/portainer"
	"github.com/spf13/cobra"
)

func newContainerCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "container",
		Short: "Interact with containers via Portainer proxies",
	}

	cmd.AddCommand(newContainerListCmd())
	return cmd
}

func newContainerListCmd() *cobra.Command {
	var output string
	var endpointID int
	var includeAll bool

	cmd := &cobra.Command{
		Use:   "ls",
		Short: "List containers from an endpoint",
		RunE: func(cmd *cobra.Command, args []string) error {
			if endpointID == 0 {
				return fmt.Errorf("endpoint id is required (use --endpoint)")
			}

			client, err := clientFromActiveProfile()
			if err != nil {
				return err
			}

			api := portainer.New(client)
			containers, err := api.ListContainers(endpointID, includeAll)
			if err != nil {
				return err
			}

			switch output {
			case "json", "yaml", "raw":
				return writeFormatted(cmd, output, containers)
			default:
				tw := tabwriter.NewWriter(os.Stdout, 0, 0, 2, ' ', 0)
				fmt.Fprintln(tw, "ID\tNAMES\tIMAGE\tSTATE\tSTATUS")
				for _, c := range containers {
					fmt.Fprintf(tw, "%s\t%s\t%s\t%s\t%s\n", c.ID, formatNames(c.Names), c.Image, c.State, c.Status)
				}
				return tw.Flush()
			}
		},
	}

	cmd.Flags().IntVar(&endpointID, "endpoint", 0, "target endpoint/environment id")
	cmd.Flags().BoolVar(&includeAll, "all", true, "include stopped containers")
	cmd.Flags().StringVarP(&output, "output", "o", "table", "output format: table|json|yaml|raw")
	return cmd
}

func formatNames(names []string) string {
	if len(names) == 0 {
		return ""
	}
	result := names[0]
	for i := 1; i < len(names); i++ {
		result += "," + names[i]
	}
	return result
}
