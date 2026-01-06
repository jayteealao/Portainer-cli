package cli

import (
	"fmt"
	"sort"

	"github.com/portctl/portctl/pkg/config"
	"github.com/spf13/cobra"
)

func newProfileCmd() *cobra.Command {
	cmd := &cobra.Command{
		Use:   "profile",
		Short: "Manage portctl profiles",
	}

	cmd.AddCommand(newProfileListCmd())
	cmd.AddCommand(newProfileSetCmd())

	return cmd
}

func newProfileListCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List configured profiles",
		RunE: func(cmd *cobra.Command, args []string) error {
			profiles := cfgManager.List()
			sort.Slice(profiles, func(i, j int) bool { return profiles[i].Name < profiles[j].Name })
			for _, p := range profiles {
				fmt.Fprintf(cmd.OutOrStdout(), "%s\t%s\n", p.Name, p.BaseURL)
			}
			return nil
		},
	}
}

func newProfileSetCmd() *cobra.Command {
	var name, baseURL, apiKey, jwt, pathPrefix, caFile, clientCert, clientKey string
	var insecure bool

	cmd := &cobra.Command{
		Use:   "set",
		Short: "Create or update a profile",
		RunE: func(cmd *cobra.Command, args []string) error {
			profile, err := cfgManager.ResolveProfile(name)
			if err != nil {
				profile = &config.Profile{Name: name}
			}

			if baseURL != "" {
				profile.BaseURL = baseURL
			}
			if apiKey != "" {
				profile.APIKey = apiKey
				profile.JWT = ""
			}
			if jwt != "" {
				profile.JWT = jwt
				profile.APIKey = ""
			}
			if pathPrefix != "" {
				profile.PathPrefix = pathPrefix
			}
			if caFile != "" {
				profile.CAFile = caFile
			}
			if clientCert != "" {
				profile.ClientCert = clientCert
			}
			if clientKey != "" {
				profile.ClientKey = clientKey
			}
			profile.Insecure = insecure || profile.Insecure

			if err := profile.Validate(); err != nil {
				return err
			}

			cfgManager.UpsertProfile(*profile)
			if err := cfgManager.Save(); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "profile %s saved\n", name)
			return nil
		},
	}

	cmd.Flags().StringVar(&name, "name", "default", "profile name")
	cmd.Flags().StringVar(&baseURL, "base-url", "", "Portainer base URL")
	cmd.Flags().StringVar(&apiKey, "api-key", "", "API key")
	cmd.Flags().StringVar(&jwt, "jwt", "", "JWT token")
	cmd.Flags().StringVar(&pathPrefix, "path-prefix", "", "reverse proxy path prefix")
	cmd.Flags().StringVar(&caFile, "ca-file", "", "CA file path")
	cmd.Flags().StringVar(&clientCert, "client-cert", "", "client certificate path")
	cmd.Flags().StringVar(&clientKey, "client-key", "", "client key path")
	cmd.Flags().BoolVar(&insecure, "insecure", false, "skip TLS verification")

	return cmd
}
