package jobs

import (
	"context"
	"time"

	"github.com/wernisag/ansible-cps/internal/evidence"
)

// Reap переводит job с просроченным heartbeat и его running-хосты в
// unknown(executor_lost) (AC-FS-19). Вызывается тикером; now инъектируется.
func Reap(ctx context.Context, store evidence.Store, proj Projection, queue Queue, timeout time.Duration, now time.Time) error {
	expired, err := queue.Expired(ctx, now.Add(-timeout))
	if err != nil {
		return err
	}
	for _, jobID := range expired {
		state, err := proj.Read(ctx, jobID)
		if err != nil {
			return err
		}
		if err := Record(ctx, store, proj, jobID, evidence.NewEvent{
			Stream: "job:" + jobID, Type: evidence.JobStateChanged, Actor: evidence.Actor{Kind: "system"},
			Data: evidence.JobStateData{From: string(state.Status), To: string(JobUnknown), Reason: string(ReasonExecutorLost)},
		}); err != nil {
			return err
		}
		for _, h := range state.Hosts {
			if h.Status != HostRunning {
				continue
			}
			if err := Record(ctx, store, proj, jobID, evidence.NewEvent{
				Stream: "job:" + jobID, Type: evidence.HostStateChanged, Actor: evidence.Actor{Kind: "system"},
				Data: evidence.HostStateData{FQDN: h.FQDN, From: string(h.Status), To: string(HostUnknown), Reason: string(ReasonExecutorLost)},
			}); err != nil {
				return err
			}
		}
		if err := queue.Complete(ctx, jobID); err != nil {
			return err
		}
	}
	return nil
}
