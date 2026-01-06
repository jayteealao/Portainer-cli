package cli

import (
	"fmt"
	"os"

	"github.com/portctl/portctl/pkg/config"
	"github.com/portctl/portctl/pkg/httpclient"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

const (
	defaultConfigPath = "~/.config/portctl/config.yaml"
	version           = "0.1.0"
)

var (
	cfgManager *config.Manager
	activeCfg  *config.Profile
)

// Execute starts the CLI.
func Execute() {
	rootCmd := newRootCmd()
	if err := rootCmd.Execute(); err != nil {
		fmt.Fprintf(os.Stderr, "error: %v\n", err)
		os.Exit(1)
	}
}

func newRootCmd() *cobra.Command {
	rootCmd := &cobra.Command{
		Use:   "portctl",
		Short: "portctl controls Portainer and its proxies via CLI & TUI",
		PersistentPreRunE: func(cmd *cobra.Command, args []string) error {
			if cfgManager != nil {
				return nil
			}
			configPath, _ := cmd.Flags().GetString("config")
			profileName, _ := cmd.Flags().GetString("profile")

			manager, err := config.NewManager(configPath)
			if err != nil {
				return err
			}
			cfgManager = manager

			profile, err := cfgManager.ResolveProfile(profileName)
			if err != nil {
				return err
			}
			activeCfg = profile

			return nil
		},
	}

	rootCmd.PersistentFlags().String("config", defaultConfigPath, "config file path (default: ~/.config/portctl/config.yaml)")
	rootCmd.PersistentFlags().StringP("profile", "p", "default", "profile to use")
	rootCmd.PersistentFlags().Bool("insecure", false, "skip TLS verification")
	rootCmd.PersistentFlags().String("ca-file", "", "custom CA certificate file")
	rootCmd.PersistentFlags().String("client-cert", "", "client certificate (PEM) for mTLS")
	rootCmd.PersistentFlags().String("client-key", "", "client key (PEM) for mTLS")
	rootCmd.PersistentFlags().String("base-url", "", "override profile base URL")
	rootCmd.PersistentFlags().String("api-key", "", "override profile API key")
	rootCmd.PersistentFlags().String("jwt", "", "override profile JWT")
	rootCmd.PersistentFlags().String("path-prefix", "", "reverse proxy path prefix (e.g. /portainer)")
	rootCmd.PersistentFlags().Duration("timeout", httpclient.DefaultTimeout, "request timeout")

	viper.BindPFlag("insecure", rootCmd.PersistentFlags().Lookup("insecure"))
	viper.BindPFlag("ca_file", rootCmd.PersistentFlags().Lookup("ca-file"))
	viper.BindPFlag("client_cert", rootCmd.PersistentFlags().Lookup("client-cert"))
	viper.BindPFlag("client_key", rootCmd.PersistentFlags().Lookup("client-key"))
	viper.BindPFlag("base_url", rootCmd.PersistentFlags().Lookup("base-url"))
	viper.BindPFlag("api_key", rootCmd.PersistentFlags().Lookup("api-key"))
	viper.BindPFlag("jwt", rootCmd.PersistentFlags().Lookup("jwt"))
	viper.BindPFlag("path_prefix", rootCmd.PersistentFlags().Lookup("path-prefix"))
	viper.BindPFlag("timeout", rootCmd.PersistentFlags().Lookup("timeout"))

	rootCmd.AddCommand(newVersionCmd())
	rootCmd.AddCommand(newLoginCmd())
	rootCmd.AddCommand(newAPIRawCmd())
	rootCmd.AddCommand(newDockerProxyCmd())
	rootCmd.AddCommand(newKubeProxyCmd())
	rootCmd.AddCommand(newEndpointCmd())
	rootCmd.AddCommand(newStackCmd())
	rootCmd.AddCommand(newContainerCmd())
	rootCmd.AddCommand(newProfileCmd())
	rootCmd.AddCommand(newTUICmd())

	return rootCmd
}

func clientFromActiveProfile() (*httpclient.Client, error) {
	if activeCfg == nil {
		return nil, fmt.Errorf("no active profile configured")
	}

	overrides := config.ProfileOverrides{
		APIKey:     viper.GetString("api_key"),
		JWT:        viper.GetString("jwt"),
		BaseURL:    viper.GetString("base_url"),
		Insecure:   viper.GetBool("insecure"),
		CAFile:     viper.GetString("ca_file"),
		ClientCert: viper.GetString("client_cert"),
		ClientKey:  viper.GetString("client_key"),
		PathPrefix: viper.GetString("path_prefix"),
		Timeout:    viper.GetDuration("timeout"),
	}

	resolved := activeCfg.WithOverrides(overrides)

	return httpclient.NewClient(resolved)
}
