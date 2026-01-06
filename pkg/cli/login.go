package cli

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/portctl/portctl/pkg/config"
	"github.com/spf13/cobra"
)

type loginRequest struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type loginResponse struct {
	JWT string `json:"jwt"`
}

func newLoginCmd() *cobra.Command {
	var username, password string

	cmd := &cobra.Command{
		Use:   "login",
		Short: "Authenticate with Portainer and cache a JWT",
		RunE: func(cmd *cobra.Command, args []string) error {
			if username == "" || password == "" {
				return fmt.Errorf("username and password are required")
			}
			client, err := clientFromActiveProfile()
			if err != nil {
				return err
			}

			payload, _ := json.Marshal(loginRequest{Username: username, Password: password})
			resp, err := client.Request(http.MethodPost, "/api/auth", http.Header{"Content-Type": []string{"application/json"}}, bytes.NewReader(payload), nil)
			if err != nil {
				return err
			}
			defer resp.Body.Close()

			if resp.StatusCode >= 300 {
				body, _ := io.ReadAll(resp.Body)
				return fmt.Errorf("login failed: %s: %s", resp.Status, string(body))
			}

			var lr loginResponse
			if err := json.NewDecoder(resp.Body).Decode(&lr); err != nil {
				return err
			}

			activeCfg.JWT = lr.JWT
			cfgManager.UpsertProfile(*activeCfg)
			if err := cfgManager.Save(); err != nil {
				return err
			}

			fmt.Fprintf(cmd.OutOrStdout(), "login successful; JWT cached for profile %s\n", activeCfg.Name)
			return nil
		},
	}

	cmd.Flags().StringVarP(&username, "username", "u", "", "Portainer username")
	cmd.Flags().StringVarP(&password, "password", "p", "", "Portainer password")

	return cmd
}
