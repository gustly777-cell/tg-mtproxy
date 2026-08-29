package main

import (
	"log"

	"tg-mtproxy/cmd"
	"tg-mtproxy/internal/service"

	kservice "github.com/kardianos/service"
)

func main() {
	// When started by Windows SCM or systemd, run in service mode.
	if !kservice.Interactive() {
		if err := service.RunAsService(); err != nil {
			log.Fatal(err)
		}
		return
	}
	cmd.Execute()
}
