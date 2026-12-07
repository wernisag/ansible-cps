package jobs

import "fmt"

// ErrInvalidTransition — недопустимый переход (docs/03 §3, AC-FS-21):
// сервис пишет unknown(invalid_transition) и останавливает job, не «чинит».
var ErrInvalidTransition = fmt.Errorf("jobs: invalid transition")

var jobTransitions = map[JobStatus][]JobStatus{
	"":          {JobPlanned, JobRejected},
	JobPlanned:  {JobQueued, JobCancelled},
	JobQueued:   {JobRunning, JobCancelled},
	JobRunning:  {JobSucceeded, JobPartial, JobFailed, JobUnknown},
}

func ValidateJobTransition(from, to JobStatus) error {
	if _, err := ParseJobStatus(string(to)); err != nil {
		return err
	}
	if from != "" {
		if _, err := ParseJobStatus(string(from)); err != nil {
			return err
		}
	}
	for _, allowed := range jobTransitions[from] {
		if allowed == to {
			return nil
		}
	}
	return fmt.Errorf("%w: job %q -> %q", ErrInvalidTransition, from, to)
}

var hostTransitions = map[HostStatus][]HostStatus{
	"":            {HostPending},
	HostPending:   {HostRunning, HostCancelled, HostRejected, HostSkippedUnsupported},
	HostRunning:   {HostOK, HostChanged, HostFailed, HostUnknown},
}

func ValidateHostTransition(from, to HostStatus) error {
	if _, err := ParseHostStatus(string(to)); err != nil {
		return err
	}
	if from != "" {
		if _, err := ParseHostStatus(string(from)); err != nil {
			return err
		}
	}
	for _, allowed := range hostTransitions[from] {
		if allowed == to {
			return nil
		}
	}
	return fmt.Errorf("%w: host %q -> %q", ErrInvalidTransition, from, to)
}

// ValidateReason — пара (статус, причина) из закрытых перечней docs/03 §4.
func ValidateReason(status HostStatus, reason Reason) error {
	var allowed []Reason
	switch status {
	case HostFailed:
		allowed = FailReasons()
	case HostUnknown:
		allowed = UnknownReasons()
	case HostRejected:
		allowed = RejectedReasons()
	default:
		if reason != "" {
			return fmt.Errorf("jobs: status %q must not carry a reason", status)
		}
		return nil
	}
	if reason == "" {
		return fmt.Errorf("jobs: status %q requires a reason", status)
	}
	for _, r := range allowed {
		if r == reason {
			return nil
		}
	}
	return fmt.Errorf("jobs: reason %q not allowed for status %q", reason, status)
}
