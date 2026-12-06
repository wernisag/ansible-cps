package main

import (
	"flag"
	"fmt"
	"net/http"

	"github.com/wernisag/ansible-cps/internal/api"
)

func serverCmd(args []string) error {
	fl := flag.NewFlagSet("server", flag.ContinueOnError)
	path := fl.String("config", "", "path to configuration YAML")
	listen := fl.String("listen", "", "override listen address")
	if err := fl.Parse(args); err != nil {
		return err
	}
	if *path == "" {
		return fmt.Errorf("--config is required")
	}
	cfg, err := loadConfig(*path)
	if err != nil {
		return err
	}
	addr := cfg.Server.Listen
	if *listen != "" {
		addr = *listen
	}
	fmt.Println("server: listening on", addr, "(TLS termination arrives with secrets module, M3)")
	return http.ListenAndServe(addr, api.Handler(api.Probes{}))
}
