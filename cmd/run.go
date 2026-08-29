package cmd

import (
	"fmt"
	"tg-mtproxy/internal/config"
	"tg-mtproxy/internal/firewall"
	"tg-mtproxy/internal/proxy"
	"tg-mtproxy/internal/stats"

	"github.com/spf13/cobra"
)

var (
	flagPort    int
	flagSecret  string
	flagLogging bool
)

var runCmd = &cobra.Command{
	Use:   "run",
	Short: "Start the MTProto proxy in the foreground",
	RunE:  startProxy,
}

func startProxy(_ *cobra.Command, _ []string) error {
	cfg, err := config.Load()
	if err != nil {
		return err
	}
	if flagPort > 0 {
		cfg.Port = flagPort
	}
	if flagSecret != "" {
		cfg.Secret = flagSecret
	}

	fmt.Printf("=== tg-mtproxy ===\n")
	fmt.Printf("Port    : %d\n", cfg.Port)
	fmt.Printf("Secret  : %s\n", cfg.Secret)
	fmt.Printf("Config  : %s\n", config.ConfigPath())
	fmt.Printf("Mgmt API: 127.0.0.1:%d\n\n", stats.MgmtPort(cfg.Port))
	fmt.Printf("Telegram link:\n%s\n\n", cfg.TelegramLink())

	if !flagLogging {
		fmt.Printf("[logging disabled — use --log to enable connection events]\n\n")
	}

	if err := firewall.EnsureAllowed(cfg.Port); err != nil {
		fmt.Printf("[warn] firewall: %v\n", err)
	}

	tracker := stats.New()
	go tracker.ServeAPI(stats.MgmtPort(cfg.Port))

	srv := proxy.NewServer(cfg, tracker, flagLogging)
	return srv.ListenAndServe()
}

func init() {
	runCmd.Flags().IntVarP(&flagPort, "port", "p", 0, "Port to listen on (overrides config)")
	runCmd.Flags().StringVarP(&flagSecret, "secret", "s", "", "Secret in hex (overrides config)")
	runCmd.Flags().BoolVar(&flagLogging, "log", false, "Enable connection event logging")
}
