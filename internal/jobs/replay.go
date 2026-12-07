package jobs

import (
	"context"
	"encoding/json"
	"fmt"
	"sort"

	"github.com/wernisag/ansible-cps/internal/evidence"
)

// JobState — проекция потока job (docs/03 §3/§4). Истина — evidence;
// таблица jobs/host_results — производная (AC-FR10-2).
type JobState struct {
	Status JobStatus
	Reason Reason
	Hosts  []HostResult
}

func (s JobState) host(fqdn string) *HostResult {
	for i := range s.Hosts {
		if s.Hosts[i].FQDN == fqdn {
			return &s.Hosts[i]
		}
	}
	return nil
}

// ApplyEvent — чистый шаг свёртки: одно событие обновляет состояние.
// Используется и Replay, и инкрементальной проекцией (одна истина).
func ApplyEvent(s JobState, ev evidence.Event) (JobState, error) {
	switch ev.Type {
	case evidence.JobStateChanged:
		var d evidence.JobStateData
		if err := json.Unmarshal(ev.Data, &d); err != nil {
			return s, err
		}
		to, err := ParseJobStatus(d.To)
		if err != nil {
			return s, err
		}
		s.Status = to
		s.Reason = Reason(d.Reason)
	case evidence.HostStateChanged:
		var d evidence.HostStateData
		if err := json.Unmarshal(ev.Data, &d); err != nil {
			return s, err
		}
		to, err := ParseHostStatus(d.To)
		if err != nil {
			return s, err
		}
		h := s.host(d.FQDN)
		if h == nil {
			s.Hosts = append(s.Hosts, HostResult{FQDN: d.FQDN})
			h = &s.Hosts[len(s.Hosts)-1]
		}
		h.Status = to
		h.Reason = Reason(d.Reason)
	case evidence.VerifyResult:
		var d evidence.VerifyResultData
		if err := json.Unmarshal(ev.Data, &d); err != nil {
			return s, err
		}
		v, err := ParseVerification(d.Result)
		if err != nil {
			return s, err
		}
		h := s.host(d.FQDN)
		if h == nil {
			return s, fmt.Errorf("jobs: verify.result for unknown host %s", d.FQDN)
		}
		h.Verification = v
	default:
		// события других типов не меняют состояние job
	}
	sort.Slice(s.Hosts, func(i, j int) bool { return s.Hosts[i].FQDN < s.Hosts[j].FQDN })
	return s, nil
}

// ReplayJob восстанавливает состояние job только из событий потока job:<id>.
func ReplayJob(ctx context.Context, store evidence.Store, jobID string) (JobState, error) {
	return evidence.Replay(ctx, store, "job:"+jobID, func(evs []evidence.Event) (JobState, error) {
		var s JobState
		for _, ev := range evs {
			var err error
			s, err = ApplyEvent(s, ev)
			if err != nil {
				return JobState{}, err
			}
		}
		return s, nil
	})
}
