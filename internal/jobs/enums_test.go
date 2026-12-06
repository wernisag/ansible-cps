package jobs

import (
	"encoding/json"
	"testing"
)

// AC: AC-FR08-2
func TestUnknownStatusIsError(t *testing.T) {
	if _, err := ParseJobStatus("completed"); err == nil {
		t.Fatal("unknown job status must be an error, not a default")
	}
	if _, err := ParseHostStatus("done"); err == nil {
		t.Fatal("unknown host status must be an error")
	}
	if _, err := ParseReason("because"); err == nil {
		t.Fatal("unknown reason must be an error")
	}
	if _, err := ParseVerification("probably"); err == nil {
		t.Fatal("unknown verification must be an error")
	}
	var s JobStatus
	if err := json.Unmarshal([]byte(`"completed"`), &s); err == nil {
		t.Fatal("UnmarshalJSON must reject unknown job status")
	}
	var h HostStatus
	if err := json.Unmarshal([]byte(`"done"`), &h); err == nil {
		t.Fatal("UnmarshalJSON must reject unknown host status")
	}
	if _, err := json.Marshal(JobStatus("completed")); err == nil {
		t.Fatal("MarshalJSON must reject unknown job status")
	}
	if _, err := json.Marshal(HostStatus("done")); err == nil {
		t.Fatal("MarshalJSON must reject unknown host status")
	}
}

// AC: AC-FR08-2
func TestKnownStatusesRoundTrip(t *testing.T) {
	for _, s := range AllJobStatuses() {
		b, err := json.Marshal(s)
		if err != nil {
			t.Fatalf("%s: %v", s, err)
		}
		var got JobStatus
		if err := json.Unmarshal(b, &got); err != nil || got != s {
			t.Fatalf("%s round trip: %v %v", s, got, err)
		}
	}
	for _, s := range AllHostStatuses() {
		b, err := json.Marshal(s)
		if err != nil {
			t.Fatalf("%s: %v", s, err)
		}
		var got HostStatus
		if err := json.Unmarshal(b, &got); err != nil || got != s {
			t.Fatalf("%s round trip: %v %v", s, got, err)
		}
	}
	for _, r := range AllReasons() {
		if _, err := ParseReason(string(r)); err != nil {
			t.Fatalf("%s: %v", r, err)
		}
	}
}

func TestReasonCategoriesDisjoint(t *testing.T) {
	seen := map[Reason]bool{}
	for _, group := range [][]Reason{FailReasons(), UnknownReasons(), RejectedReasons()} {
		for _, r := range group {
			if seen[r] {
				t.Fatalf("reason %s in two categories", r)
			}
			seen[r] = true
		}
	}
	if len(seen) != len(AllReasons()) {
		t.Fatal("AllReasons must equal union of categories")
	}
}
