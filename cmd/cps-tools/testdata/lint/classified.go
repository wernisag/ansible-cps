//go:build lintfixture

package lintfixture

import "errors"

var errSentinel = errors.New("sentinel")

func do3() error { return nil }

type result struct {
	Status string
	Reason string
}

func classify(err error) (string, string) {
	if errors.Is(err, errSentinel) {
		return "failed", err.Error()
	}
	return "unknown", err.Error()
}

// Ошибка классифицируется в результат перед возвратом — не проглатывание.
func classified() result {
	var r result
	err := do3()
	if err != nil {
		r.Status, r.Reason = classify(err)
		return r
	}
	r.Status = "passed"
	return r
}

func sentinelBranch() result {
	var r result
	err := do3()
	if err != nil {
		if errors.Is(err, errSentinel) {
			r.Status, r.Reason = "failed", "sentinel"
			return r
		}
		r.Status, r.Reason = classify(err)
		return r
	}
	return r
}
