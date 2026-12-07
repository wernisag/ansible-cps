package main

import (
	"fmt"
	"os"
)

func main() {
	if err := run(os.Args[1:]); err != nil {
		fmt.Fprintln(os.Stderr, "cps-tools:", err)
		os.Exit(1)
	}
}

func run(args []string) error {
	if len(args) == 0 {
		return fmt.Errorf("usage: cps-tools <command> [args]; commands: generate, check-catalog, verify-config, verify-api, lint-errors, scan-secrets, trace-check, report")
	}
	switch args[0] {
	case "generate":
		return generate(args[1:])
	case "check-catalog":
		return checkCatalog(args[1:])
	case "verify-config":
		return verifyConfig(args[1:])
	case "verify-api":
		return verifyAPI(args[1:])
	case "verify-db-enums":
		return verifyDBEnums(args[1:])
	case "lint-errors":
		return lintErrors(args[1:])
	case "scan-secrets":
		return scanSecrets(args[1:])
	case "trace-check":
		return traceCheck(args[1:])
	case "report":
		return report(args[1:])
	default:
		return fmt.Errorf("unknown command %q", args[0])
	}
}
