//go:build lintfixture

package lintfixture

import "fmt"

func do2() error { return nil }

func propagated() error {
	err := do2()
	if err != nil {
		return fmt.Errorf("context: %w", err)
	}
	return nil
}

func direct() error {
	if err := do2(); err != nil {
		return err
	}
	return nil
}
