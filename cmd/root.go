package cmd

import (
	"fmt"
	"os"

	"github.com/spf13/cobra"
)

var rootCmd = &cobra.Command{
	Use:     "tg-mtproxy",
	Version: "v1.0.0",
	Short:   "MTProto proxy server for Telegram",
	Long: `tg-mtproxy — self-contained MTProto proxy server.

Run once to start in the foreground (auto-generates config on first use):
  tg-mtproxy

Install as a permanent system service:
  tg-mtproxy install       (Windows: run as Administrator / Linux: run as root)
  tg-mtproxy uninstall

Other commands:
  tg-mtproxy status        show config and Telegram link
  tg-mtproxy gen-secret    generate a new random secret`,
	RunE: startProxy, // default action: start the proxy
}

func Execute() {
	if err := rootCmd.Execute(); err != nil {
		fmt.Println(err)
		os.Exit(1)
	}
}

func init() {
	rootCmd.AddCommand(runCmd)
	rootCmd.AddCommand(installCmd)
	rootCmd.AddCommand(uninstallCmd)
	rootCmd.AddCommand(genSecretCmd)
	rootCmd.AddCommand(statusCmd)
	rootCmd.AddCommand(checkCmd)
	rootCmd.AddCommand(countCmd)
	rootCmd.AddCommand(connectionsCmd)
	rootCmd.AddCommand(disconnectCmd)
	rootCmd.AddCommand(banCmd)
	rootCmd.AddCommand(unbanCmd)
	rootCmd.AddCommand(bansCmd)

	// Share the same flags on the root command so `tg-mtproxy --port 8443` works too.
	rootCmd.Flags().IntVarP(&flagPort, "port", "p", 0, "Port to listen on")
	rootCmd.Flags().StringVarP(&flagSecret, "secret", "s", "", "Secret in hex")
}
