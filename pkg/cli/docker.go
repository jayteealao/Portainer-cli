package cli

import (
	"bytes"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"os"
	"strings"

	"github.com/portctl/portctl/pkg/cli/output"
	"github.com/spf13/cobra"
)

func newDockerProxyCmd() *cobra.Command {
	var method string
	var headers []string
	var queries []string
	var data string
	var outputFormat string
	var curlOnly bool
	var dryRun bool

	cmd := &cobra.Command{
		Use:   "docker <endpoint-id> <path>",
		Short: "Proxy arbitrary Docker API requests via Portainer",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			endpointID := args[0]
			path := args[1]

			client, err := clientFromActiveProfile()
			if err != nil {
				return err
			}

			head := parseKeyVals(headers)
			query := parseValues(queries)

			var body io.Reader
			if data != "" {
				if strings.HasPrefix(data, "@") {
					b, err := os.ReadFile(strings.TrimPrefix(data, "@"))
					if err != nil {
						return err
					}
					body = bytes.NewReader(b)
				} else {
					body = strings.NewReader(data)
				}
			}

			fullPath := fmt.Sprintf("/api/endpoints/%s/docker%s", endpointID, path)

			if curlOnly || dryRun {
				fmt.Fprintln(cmd.OutOrStdout(), curlEquivalent(client, method, fullPath, head, query, data))
				if dryRun {
					return nil
				}
			}

			resp, err := client.Request(method, fullPath, head, body, query)
			if err != nil {
				return err
			}
			defer resp.Body.Close()

			if resp.StatusCode >= 300 {
				b, _ := io.ReadAll(resp.Body)
				return fmt.Errorf("request failed: %s: %s", resp.Status, string(b))
			}

			formatter := output.New(outputFormat)
			return formatter.FormatResponse(cmd.OutOrStdout(), resp)
		},
	}

	cmd.Flags().StringVar(&method, "method", http.MethodGet, "HTTP method")
	cmd.Flags().StringSliceVar(&headers, "header", nil, "header key=val")
	cmd.Flags().StringSliceVar(&queries, "query", nil, "query key=val")
	cmd.Flags().StringVar(&data, "data", "", "inline body or @file")
	cmd.Flags().StringVarP(&outputFormat, "output", "o", "table", "output format")
	cmd.Flags().BoolVar(&curlOnly, "curl", false, "print curl")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "show curl and exit")

	return cmd
}

func newKubeProxyCmd() *cobra.Command {
	var method string
	var headers []string
	var queries []string
	var data string
	var outputFormat string
	var curlOnly bool
	var dryRun bool

	cmd := &cobra.Command{
		Use:   "kube <endpoint-id> <path>",
		Short: "Proxy arbitrary Kubernetes API requests via Portainer",
		Args:  cobra.ExactArgs(2),
		RunE: func(cmd *cobra.Command, args []string) error {
			endpointID := args[0]
			path := args[1]

			client, err := clientFromActiveProfile()
			if err != nil {
				return err
			}

			head := parseKeyVals(headers)
			query := parseValues(queries)

			var body io.Reader
			if data != "" {
				if strings.HasPrefix(data, "@") {
					b, err := os.ReadFile(strings.TrimPrefix(data, "@"))
					if err != nil {
						return err
					}
					body = bytes.NewReader(b)
				} else {
					body = strings.NewReader(data)
				}
			}

			fullPath := fmt.Sprintf("/api/endpoints/%s/kubernetes%s", endpointID, path)

			if curlOnly || dryRun {
				fmt.Fprintln(cmd.OutOrStdout(), curlEquivalent(client, method, fullPath, head, query, data))
				if dryRun {
					return nil
				}
			}

			resp, err := client.Request(method, fullPath, head, body, query)
			if err != nil {
				return err
			}
			defer resp.Body.Close()

			if resp.StatusCode >= 300 {
				b, _ := io.ReadAll(resp.Body)
				return fmt.Errorf("request failed: %s: %s", resp.Status, string(b))
			}

			formatter := output.New(outputFormat)
			return formatter.FormatResponse(cmd.OutOrStdout(), resp)
		},
	}

	cmd.Flags().StringVar(&method, "method", http.MethodGet, "HTTP method")
	cmd.Flags().StringSliceVar(&headers, "header", nil, "header key=val")
	cmd.Flags().StringSliceVar(&queries, "query", nil, "query key=val")
	cmd.Flags().StringVar(&data, "data", "", "inline body or @file")
	cmd.Flags().StringVarP(&outputFormat, "output", "o", "table", "output format")
	cmd.Flags().BoolVar(&curlOnly, "curl", false, "print curl")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "show curl and exit")

	return cmd
}
