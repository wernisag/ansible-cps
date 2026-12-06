//go:build lintfixture

package lintfixture

func unmarked() {
	defer func() {
		_ = recover()
	}()
}

// cps:boundary recover
func markedBoundary() {
	defer func() {
		_ = recover()
	}()
}
