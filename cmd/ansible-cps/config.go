package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"github.com/wernisag/ansible-cps/internal/config"
)

func loadConfig(path string) (*config.Config, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	cfg, errs := config.Load(data)
	if len(errs) > 0 {
		var parts []string
		for _, e := range errs {
			parts = append(parts, e.Error())
		}
		return cfg, fmt.Errorf("invalid configuration:\n  %s", strings.Join(parts, "\n  "))
	}
	return cfg, nil
}

func configValidate(args []string) error {
	fl := flag.NewFlagSet("config validate", flag.ContinueOnError)
	path := fl.String("config", "", "path to configuration YAML")
	if err := fl.Parse(args); err != nil {
		return err
	}
	if *path == "" {
		return fmt.Errorf("--config is required")
	}
	if _, err := loadConfig(*path); err != nil {
		return err
	}
	fmt.Println("config validate: ok")
	return nil
}
