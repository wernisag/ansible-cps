package jobs

import (
	"errors"
	"testing"
)

// AC: AC-FS-21
func TestInvalidJobTransition(t *testing.T) {
	if err := ValidateJobTransition(JobPlanned, JobRunning); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("planned->running must be invalid: %v", err)
	}
	if err := ValidateJobTransition(JobSucceeded, JobRunning); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("terminal->running must be invalid: %v", err)
	}
	if err := ValidateJobTransition("", JobPlanned); err != nil {
		t.Fatalf("initial->planned: %v", err)
	}
	if err := ValidateJobTransition(JobRunning, JobPartial); err != nil {
		t.Fatalf("running->partial: %v", err)
	}
	if err := ValidateJobTransition(JobQueued, JobCancelled); err != nil {
		t.Fatalf("queued->cancelled: %v", err)
	}
}

// AC: AC-FR08-2
func TestUnknownStatusInTransitionRejected(t *testing.T) {
	if err := ValidateJobTransition(JobPlanned, JobStatus("bogus")); err == nil {
		t.Fatal("unknown target status must be rejected")
	}
	if err := ValidateHostTransition(HostPending, HostStatus("bogus")); err == nil {
		t.Fatal("unknown host status must be rejected")
	}
}

func TestHostTransitions(t *testing.T) {
	if err := ValidateHostTransition(HostPending, HostRunning); err != nil {
		t.Fatal(err)
	}
	if err := ValidateHostTransition(HostRunning, HostChanged); err != nil {
		t.Fatal(err)
	}
	if err := ValidateHostTransition(HostOK, HostRunning); !errors.Is(err, ErrInvalidTransition) {
		t.Fatalf("terminal host status must not transition: %v", err)
	}
	if err := ValidateHostTransition(HostPending, HostSkippedUnsupported); err != nil {
		t.Fatal(err)
	}
}

func TestValidateReason(t *testing.T) {
	if err := ValidateReason(HostFailed, ReasonUnreachable); err != nil {
		t.Fatal(err)
	}
	if err := ValidateReason(HostFailed, ReasonHostBlocked); err == nil {
		t.Fatal("rejected reason must not be valid for failed")
	}
	if err := ValidateReason(HostRejected, ReasonHostBlocked); err != nil {
		t.Fatal(err)
	}
	if err := ValidateReason(HostUnknown, ReasonExecutorLost); err != nil {
		t.Fatal(err)
	}
	if err := ValidateReason(HostOK, ""); err != nil {
		t.Fatal(err)
	}
	if err := ValidateReason(HostOK, ReasonUnreachable); err == nil {
		t.Fatal("ok must not carry a reason")
	}
	if err := ValidateReason(HostFailed, ""); err == nil {
		t.Fatal("failed requires a reason")
	}
}

func TestOutcome(t *testing.T) {
	verified := func(s HostStatus) HostResult { return HostResult{Status: s, Verification: Verified} }
	cases := []struct {
		name  string
		hosts []HostResult
		want  JobStatus
		err   bool
	}{
		{"all verified ok", []HostResult{verified(HostOK), verified(HostChanged)}, JobSucceeded, false},
		{"changed without verified not success", []HostResult{{Status: HostChanged, Verification: Unverified}}, JobFailed, false},
		{"mixed", []HostResult{verified(HostOK), {Status: HostFailed, Reason: ReasonUnreachable}}, JobPartial, false},
		{"none success", []HostResult{{Status: HostFailed, Reason: ReasonUnreachable}, {Status: HostRejected, Reason: ReasonHostBlocked}}, JobFailed, false},
		{"still running", []HostResult{{Status: HostRunning}}, "", true},
		{"empty", nil, "", true},
	}
	for _, c := range cases {
		t.Run(c.name, func(t *testing.T) {
			got, err := Outcome(c.hosts)
			if c.err {
				if err == nil {
					t.Fatal("expected error")
				}
				return
			}
			if err != nil || got != c.want {
				t.Fatalf("got %q err %v want %q", got, err, c.want)
			}
		})
	}
}
