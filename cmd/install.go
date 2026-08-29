package cmd

import (
	"fmt"
	"tg-mtproxy/internal/config"
	"tg-mtproxy/internal/firewall"
	"tg-mtproxy/internal/service"

	"github.com/spf13/cobra"
)

var installCmd = &cobra.Command{
	Use:   "install",
	Short: "Install and start tg-mtproxy as a system service",
	Long: `Installs tg-mtproxy as:
  - Windows Service  (run as Administrator)
  - Linux systemd unit (run as root)`,
	RunE: func(_ *cobra.Command, _ []string) error {
		fmt.Println("Installing service...")
		cfg, err := config.Load()
		if err != nil {
			return err
		}
		if fwErr := firewall.EnsureAllowed(cfg.Port); fwErr != nil {
			fmt.Printf("[warn] firewall: %v\n", fwErr)
		} else {
			fmt.Printf("Firewall rule added for port %d\n", cfg.Port)
		}
		if err := service.Install(); err != nil {
			return err
		}
		fmt.Println("Service installed and started.")
		fmt.Println("To view logs:")
		fmt.Println("  Windows : Get-EventLog -LogName Application -Source tg-mtproxy")
		fmt.Println("  Linux   : journalctl -u tg-mtproxy -f")
		return nil
	},
}
