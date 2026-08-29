package cmd

import (
	"fmt"
	"net"
	"tg-mtproxy/internal/config"
	"time"

	"github.com/spf13/cobra"
)

var checkCmd = &cobra.Command{
	Use:   "check",
	Short: "Diagnose whether the proxy port is reachable",
	RunE: func(_ *cobra.Command, _ []string) error {
		cfg, err := config.Load()
		if err != nil {
			return err
		}

		addr := fmt.Sprintf("127.0.0.1:%d", cfg.Port)
		fmt.Printf("Checking local port %d...\n", cfg.Port)
		conn, err := net.DialTimeout("tcp", addr, 2*time.Second)
		if err != nil {
			fmt.Printf("  [FAIL] Cannot reach %s — proxy is NOT running or failed to bind.\n", addr)
			fmt.Printf("         Start the proxy first with: tg-mtproxy run\n")
			return nil
		}
		conn.Close()
		fmt.Printf("  [OK]   Port %d is open locally — proxy is running.\n\n", cfg.Port)

		fmt.Printf("External connectivity:\n")
		fmt.Printf("  To verify the port is reachable from the internet, run this on\n")
		fmt.Printf("  another machine or use https://portchecker.co/ with port %d.\n\n", cfg.Port)
		fmt.Printf("  If the port is open locally but NOT from the internet, you need\n")
		fmt.Printf("  to open TCP port %d in your cloud provider's firewall panel\n\n", cfg.Port)
		return nil
	},
}
