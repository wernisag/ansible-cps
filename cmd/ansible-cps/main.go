package main

import (
	"fmt"
	"os"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "ansible-cps:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: ansible-cps <command> [args]; commands: config validate, setup-check, server, worker, all")
	}
	switch args[0] {
	case "config":
		if len(args) < 2 || args[1] != "validate" {
			return fmt.Errorf("usage: ansible-cps config validate --config <path>")
		}
		return configValidate(args[2:])
	case "setup-check":
		return setupCheck(args[1:])
	case "migrate":
		return migrateCmd(args[1:])
	case "server":
		return serverCmd(args[1:])
	case "worker", "all":
		return fmt.Errorf("%s mode is not implemented until M2/M3 (executor and queue)", args[0])
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}
