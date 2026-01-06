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
	"github.com/portctl/portctl/pkg/httpclient"
	"github.com/spf13/cobra"
)

func newAPIRawCmd() *cobra.Command {
	var method string
	var headers []string
	var queries []string
	var data string
	var contentType string
	var outputFormat string
	var curlOnly bool
	var dryRun bool

	cmd := &cobra.Command{
		Use:   "api raw --path /api/stack --method GET",
		Short: "Universal REST caller for Portainer API",
		RunE: func(cmd *cobra.Command, args []string) error {
			client, err := clientFromActiveProfile()
			if err != nil {
				return err
			}

			path := cmd.Flag("path").Value.String()
			if path == "" {
				return fmt.Errorf("--path is required")
			}

			head := parseKeyVals(headers)
			query := parseValues(queries)

			var body io.Reader
			if data != "" {
				if strings.HasPrefix(data, "@") {
					file := strings.TrimPrefix(data, "@")
					content, err := os.ReadFile(file)
					if err != nil {
						return err
					}
					body = bytes.NewReader(content)
				} else {
					body = strings.NewReader(data)
				}
			}

			if contentType != "" {
				head.Set("Content-Type", contentType)
			}

			if curlOnly || dryRun {
				fmt.Fprintln(cmd.OutOrStdout(), curlEquivalent(client, method, path, head, query, data))
				if dryRun {
					return nil
				}
			}

			resp, err := client.Request(method, path, head, body, query)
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

	cmd.Flags().String("path", "", "API path (e.g. /api/stacks)")
	cmd.Flags().StringVar(&method, "method", http.MethodGet, "HTTP method")
	cmd.Flags().StringSliceVar(&headers, "header", nil, "additional header key=val")
	cmd.Flags().StringSliceVar(&queries, "query", nil, "query param key=val")
	cmd.Flags().StringVar(&data, "data", "", "inline body or @file")
	cmd.Flags().StringVar(&contentType, "content-type", "", "override content type")
	cmd.Flags().StringVarP(&outputFormat, "output", "o", "table", "output format: table|json|yaml|raw")
	cmd.Flags().BoolVar(&curlOnly, "curl", false, "print curl equivalent instead of executing")
	cmd.Flags().BoolVar(&dryRun, "dry-run", false, "render curl and exit")

	return cmd
}

func parseKeyVals(entries []string) http.Header {
	h := http.Header{}
	for _, kv := range entries {
		parts := strings.SplitN(kv, "=", 2)
		if len(parts) != 2 {
			continue
		}
		h.Add(parts[0], parts[1])
	}
	return h
}

func parseValues(entries []string) url.Values {
	v := url.Values{}
	for _, kv := range entries {
		parts := strings.SplitN(kv, "=", 2)
		if len(parts) != 2 {
			continue
		}
		v.Add(parts[0], parts[1])
	}
	return v
}

func curlEquivalent(client *httpclient.Client, method, path string, headers http.Header, query url.Values, data string) string {
	var sb strings.Builder
	sb.WriteString("curl -X ")
	sb.WriteString(method)
	sb.WriteString(" \"" + strings.TrimSuffix(client.BaseURL(), "/") + path)
	if encoded := query.Encode(); encoded != "" {
		sb.WriteString("?" + encoded)
	}
	sb.WriteString("\"")

	if client.APIKey() != "" {
		sb.WriteString(fmt.Sprintf(" -H 'X-API-Key: %s'", client.APIKey()))
	}
	if client.JWT() != "" {
		sb.WriteString(" -H 'Authorization: Bearer " + client.JWT() + "'")
	}
	for k, vals := range headers {
		for _, v := range vals {
			sb.WriteString(fmt.Sprintf(" -H '%s: %s'", k, v))
		}
	}
	if data != "" {
		sb.WriteString(" --data ")
		sb.WriteString(fmt.Sprintf("%q", data))
	}
	return sb.String()
}
