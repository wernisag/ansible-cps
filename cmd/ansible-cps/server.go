package main

import (
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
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
	mux := http.NewServeMux()
	mux.HandleFunc("/healthz", func(w http.ResponseWriter, r *http.Request) {
		w.WriteHeader(http.StatusOK)
		fmt.Fprintln(w, "ok")
	})
	// M0: внешние проверки готовности (AD/БД/ansible) не реализованы —
	// readyz честно отвечает unknown, а не «зелёный» (принцип 4).
	mux.HandleFunc("/readyz", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/problem+json")
		w.WriteHeader(http.StatusServiceUnavailable)
		if err := json.NewEncoder(w).Encode(map[string]any{
			"code":   "unknown",
			"reason": "readiness checks (AD, DB, ansible) are not implemented until M1-M3",
			"known":  []string{"configuration is valid", "process is running"},
		}); err != nil {
			http.Error(w, err.Error(), http.StatusInternalServerError)
		}
	})
	fmt.Println("server: listening on", addr, "(TLS termination arrives with secrets module, M3)")
	return http.ListenAndServe(addr, mux)
}
