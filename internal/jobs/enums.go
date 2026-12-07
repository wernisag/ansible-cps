// Package jobs владеет допустимыми статусами и причинами (docs/03-domain-model.md §3–4).
// Автомат переходов — этап M2; здесь только закрытые перечни и строгий разбор.
package jobs

import (
	"encoding/json"
	"fmt"
)

func parseEnum[T ~string](kind, s string, all []T) (T, error) {
	for _, v := range all {
		if string(v) == s {
			return v, nil
		}
	}
	var zero T
	return zero, fmt.Errorf("unknown %s %q", kind, s)
}

type JobStatus string

const (
	JobPlanned   JobStatus = "planned"
	JobQueued    JobStatus = "queued"
	JobRunning   JobStatus = "running"
	JobSucceeded JobStatus = "succeeded"
	JobPartial   JobStatus = "partial"
	JobFailed    JobStatus = "failed"
	JobCancelled JobStatus = "cancelled"
	JobUnknown   JobStatus = "unknown"
	JobRejected  JobStatus = "rejected"
)

func AllJobStatuses() []JobStatus {
	return []JobStatus{JobPlanned, JobQueued, JobRunning, JobSucceeded, JobPartial, JobFailed, JobCancelled, JobUnknown, JobRejected}
}

func ParseJobStatus(s string) (JobStatus, error) {
	return parseEnum("job status", s, AllJobStatuses())
}

func (s JobStatus) MarshalJSON() ([]byte, error) {
	if s == "" {
		return json.Marshal("")
	}
	if _, err := ParseJobStatus(string(s)); err != nil {
		return nil, err
	}
	return json.Marshal(string(s))
}

func (s *JobStatus) UnmarshalJSON(b []byte) error {
	var str string
	if err := json.Unmarshal(b, &str); err != nil {
		return err
	}
	v, err := ParseJobStatus(str)
	if err != nil {
		return err
	}
	*s = v
	return nil
}

type HostStatus string

const (
	HostPending           HostStatus = "pending"
	HostRunning           HostStatus = "running"
	HostOK                HostStatus = "ok"
	HostChanged           HostStatus = "changed"
	HostFailed            HostStatus = "failed"
	HostUnknown           HostStatus = "unknown"
	HostCancelled         HostStatus = "cancelled"
	HostRejected          HostStatus = "rejected"
	HostSkippedUnsupported HostStatus = "skipped_unsupported"
)

func AllHostStatuses() []HostStatus {
	return []HostStatus{HostPending, HostRunning, HostOK, HostChanged, HostFailed, HostUnknown, HostCancelled, HostRejected, HostSkippedUnsupported}
}

func ParseHostStatus(s string) (HostStatus, error) {
	return parseEnum("host status", s, AllHostStatuses())
}

func (s HostStatus) MarshalJSON() ([]byte, error) {
	if s == "" {
		return json.Marshal("")
	}
	if _, err := ParseHostStatus(string(s)); err != nil {
		return nil, err
	}
	return json.Marshal(string(s))
}

func (s *HostStatus) UnmarshalJSON(b []byte) error {
	var str string
	if err := json.Unmarshal(b, &str); err != nil {
		return err
	}
	v, err := ParseHostStatus(str)
	if err != nil {
		return err
	}
	*s = v
	return nil
}

type Verification string

const (
	Verified     Verification = "verified"
	Unverified   Verification = "unverified"
	Contradicted Verification = "contradicted"
)

func AllVerifications() []Verification {
	return []Verification{Verified, Unverified, Contradicted}
}

func ParseVerification(s string) (Verification, error) {
	return parseEnum("verification", s, AllVerifications())
}

func (v Verification) MarshalJSON() ([]byte, error) {
	if v == "" {
		return json.Marshal("")
	}
	if _, err := ParseVerification(string(v)); err != nil {
		return nil, err
	}
	return json.Marshal(string(v))
}

func (v *Verification) UnmarshalJSON(b []byte) error {
	var str string
	if err := json.Unmarshal(b, &str); err != nil {
		return err
	}
	parsed, err := ParseVerification(str)
	if err != nil {
		return err
	}
	*v = parsed
	return nil
}

type Reason string

const (
	ReasonUnreachable            Reason = "unreachable"
	ReasonHostKeyUntrusted       Reason = "host_key_untrusted"
	ReasonHostKeyChanged         Reason = "host_key_changed"
	ReasonAuthFailed             Reason = "auth_failed"
	ReasonPrivilegeDenied        Reason = "privilege_denied"
	ReasonManagerUnavailable     Reason = "manager_unavailable"
	ReasonSourceUnavailable      Reason = "source_unavailable"
	ReasonArtifactHashMismatch   Reason = "artifact_hash_mismatch"
	ReasonPackageNotFound        Reason = "package_not_found"
	ReasonInstallerError         Reason = "installer_error"
	ReasonConnectionLostMidInstall Reason = "connection_lost_mid_install"
	ReasonExecutorLost           Reason = "executor_lost"
	ReasonEvidenceCorrupted      Reason = "evidence_corrupted"
	ReasonInvalidTransition      Reason = "invalid_transition"
	ReasonDirectoryUnavailable   Reason = "directory_unavailable"
	ReasonHostBlocked            Reason = "host_blocked"
	ReasonHostUnknown            Reason = "host_unknown"
	ReasonHostNotReported        Reason = "host_not_reported"
	ReasonHostNotInDirectory     Reason = "host_not_in_directory"
	ReasonHostAmbiguous          Reason = "host_ambiguous"
	ReasonInvalidInput           Reason = "invalid_input"
	ReasonSecretUnavailable      Reason = "secret_unavailable"
	ReasonToolchainMismatch      Reason = "toolchain_mismatch"
	ReasonSourceNotSupportedYet  Reason = "source_not_supported_yet"
	ReasonArtifactQuarantined    Reason = "artifact_quarantined"
)

func FailReasons() []Reason {
	return []Reason{ReasonUnreachable, ReasonHostKeyUntrusted, ReasonHostKeyChanged, ReasonAuthFailed, ReasonPrivilegeDenied, ReasonManagerUnavailable, ReasonSourceUnavailable, ReasonArtifactHashMismatch, ReasonPackageNotFound, ReasonInstallerError}
}

func UnknownReasons() []Reason {
	return []Reason{ReasonConnectionLostMidInstall, ReasonExecutorLost, ReasonEvidenceCorrupted, ReasonInvalidTransition, ReasonDirectoryUnavailable}
}

func RejectedReasons() []Reason {
	return []Reason{ReasonHostBlocked, ReasonHostUnknown, ReasonHostNotReported, ReasonHostNotInDirectory, ReasonHostAmbiguous, ReasonInvalidInput, ReasonSecretUnavailable, ReasonToolchainMismatch, ReasonSourceNotSupportedYet, ReasonArtifactQuarantined}
}

func AllReasons() []Reason {
	return append(append(FailReasons(), UnknownReasons()...), RejectedReasons()...)
}

func ParseReason(s string) (Reason, error) {
	return parseEnum("reason", s, AllReasons())
}

func (r Reason) MarshalJSON() ([]byte, error) {
	if r == "" {
		return json.Marshal("")
	}
	if _, err := ParseReason(string(r)); err != nil {
		return nil, err
	}
	return json.Marshal(string(r))
}

func (r *Reason) UnmarshalJSON(b []byte) error {
	var str string
	if err := json.Unmarshal(b, &str); err != nil {
		return err
	}
	v, err := ParseReason(str)
	if err != nil {
		return err
	}
	*r = v
	return nil
}
