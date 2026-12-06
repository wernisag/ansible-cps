//go:build lintfixture

package lintfixture

func do() error { return nil }

func swallowed() error {
	err := do()
	if err != nil {
		return nil
	}
	return nil
}

func defaulted() (int, error) {
	v, err := 0, do()
	if err != nil {
		return 0, nil
	}
	return v, nil
}
