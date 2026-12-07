package jobs

import "fmt"

// HostResult — состояние одного хоста внутри job (docs/03 §4).
type HostResult struct {
	FQDN         string
	Status       HostStatus
	Reason       Reason
	Verification Verification
}

// HostSucceeded: ok/changed без verified не считается успехом (AC-FR09-2).
func HostSucceeded(h HostResult) bool {
	return (h.Status == HostOK || h.Status == HostChanged) && h.Verification == Verified
}

// Outcome — итог job как функция host-результатов (docs/03 §3, не независимая истина).
// cancelled достигается переходом отмены, не через Outcome.
func Outcome(hosts []HostResult) (JobStatus, error) {
	if len(hosts) == 0 {
		return "", fmt.Errorf("jobs: outcome of empty host set is undefined")
	}
	success := 0
	for _, h := range hosts {
		switch h.Status {
		case HostPending, HostRunning:
			return "", fmt.Errorf("jobs: host %s still %s, job not final", h.FQDN, h.Status)
		default:
			// финальные состояния учитываются ниже
		}
		if HostSucceeded(h) {
			success++
		}
	}
	switch {
	case success == len(hosts):
		return JobSucceeded, nil
	case success == 0:
		return JobFailed, nil
	default:
		return JobPartial, nil
	}
}
