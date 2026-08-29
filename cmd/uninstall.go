package cmd

import (
	"fmt"
	"tg-mtproxy/internal/firewall"
	"tg-mtproxy/internal/service"

	"github.com/spf13/cobra"
)

var uninstallCmd = &cobra.Command{
	Use:   "uninstall",
	Short: "Stop and remove the tg-mtproxy system service",
	RunE: func(_ *cobra.Command, _ []string) error {
		fmt.Println("Stopping and removing service...")
		if err := service.Uninstall(); err != nil {
			return err
		}
		firewall.RemoveRule()
		fmt.Println("Service removed.")
		return nil
	},
}
