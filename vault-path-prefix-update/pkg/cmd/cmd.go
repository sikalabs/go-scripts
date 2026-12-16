package cmd

import (
	"fmt"
	"os"
	"strings"

	"github.com/joho/godotenv"
	"github.com/sikalabs/go-scripts/vault-path-prefix-update/pkg/vault_path_prefix_update"
	"github.com/spf13/cobra"
	"github.com/spf13/viper"
)

const envPrefix = "VAULT_PATH_PREFIX_UPDATE"

// Use a dedicated viper instance so this command doesn't clash with other
// commands sharing the global viper in the sikalabs-go-scripts binary.
var v = viper.New()

var Cmd = &cobra.Command{
	Use:   "vault-path-prefix-update",
	Short: "Move Vault secrets from one path prefix to another (e.g. secret/kubernetes/dev -> secret/kubernetes/test)",
	Run: func(cmd *cobra.Command, args []string) {
		values := map[string]string{
			"addr":  v.GetString("addr"),
			"token": v.GetString("token"),
			"from":  v.GetString("from"),
			"to":    v.GetString("to"),
		}

		for _, name := range []string{"addr", "token", "from", "to"} {
			if values[name] == "" {
				envName := envPrefix + "_" + strings.ToUpper(strings.ReplaceAll(name, "-", "_"))
				fmt.Fprintf(os.Stderr, "Error: --%s is required (flag, %s env var, or .env)\n", name, envName)
				os.Exit(1)
			}
		}

		vault_path_prefix_update.VaultPathPrefixUpdate(
			values["addr"],
			values["token"],
			values["from"],
			values["to"],
			v.GetBool("delete-source"),
			v.GetBool("dry-run"),
		)
	},
}

func init() {
	Cmd.Flags().String("addr", "", "Vault address (e.g. https://vault.example.com)")
	Cmd.Flags().String("token", "", "Vault token")
	Cmd.Flags().String("from", "", "Source path prefix, including mount (e.g. secret/kubernetes/dev)")
	Cmd.Flags().String("to", "", "Target path prefix, including mount (e.g. secret/kubernetes/test)")
	Cmd.Flags().Bool("delete-source", false, "Delete secrets under the source prefix after copying (move instead of copy)")
	Cmd.Flags().Bool("dry-run", false, "Only print what would be done")

	for _, name := range []string{"addr", "token", "from", "to", "delete-source", "dry-run"} {
		v.BindPFlag(name, Cmd.Flags().Lookup(name))
	}

	if err := godotenv.Load(); err != nil && !os.IsNotExist(err) {
		fmt.Fprintf(os.Stderr, "Warning: failed to read .env: %v\n", err)
	}

	v.SetEnvPrefix(envPrefix)
	v.SetEnvKeyReplacer(strings.NewReplacer("-", "_"))
	v.AutomaticEnv()
}
