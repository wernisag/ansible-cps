package main

import (
	"context"
	"flag"
	"fmt"

	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/wernisag/ansible-cps/cmd/cpscli"
	"github.com/wernisag/ansible-cps/internal/evidence/pgstore"
)

func migrateCmd(args []string) error {
	fl := flag.NewFlagSet("migrate", flag.ContinueOnError)
	path := fl.String("config", "", "path to configuration YAML")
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
	dsn, err := cpscli.PGDSN(cfg)
	if err != nil {
		return err
	}
	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dsn)
	if err != nil {
		return fmt.Errorf("connect postgres: %w", err)
	}
	defer pool.Close()
	if err := pgstore.Migrate(ctx, pool); err != nil {
		return err
	}
	fmt.Println("migrate: applied")
	return nil
}
