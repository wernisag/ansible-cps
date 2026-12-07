// Package hosts — автоматы блокировок и доверия ключам хоста (docs/03 §4а/4б).
// Состояние восстановимо из evidence (поток host:<fqdn>, AC-FR12-4).
// LDAP-реестр и ssh-keyscan — этап M3; здесь только automata + проекции.
package hosts

import (
	"context"
	"encoding/json"
	"fmt"

	"github.com/wernisag/ansible-cps/internal/evidence"
)

// BlockingReasons — закрытый перечень (FR-12).
var blockingReasons = map[string]bool{
	"host_key_untrusted": true,
	"host_key_changed":   true,
	"auth_failed":        true,
	"privilege_denied":   true,
}

func ValidBlockingReason(r string) bool { return blockingReasons[r] }

type BlockState struct {
	FQDN    string
	Blocked bool
	Reason  string
}

func ApplyBlockEvent(s BlockState, ev evidence.Event) (BlockState, error) {
	switch ev.Type {
	case evidence.HostBlocked:
		var d evidence.HostBlockData
		if err := json.Unmarshal(ev.Data, &d); err != nil {
			return s, err
		}
		if !ValidBlockingReason(d.Reason) {
			return s, fmt.Errorf("hosts: reason %q is not blocking (FR-12)", d.Reason)
		}
		s.Blocked, s.Reason = true, d.Reason
	case evidence.HostUnblocked:
		s.Blocked, s.Reason = false, ""
	default:
		// прочие события не меняют состояние блокировки
	}
	return s, nil
}

func ReplayBlock(ctx context.Context, ev evidence.Store, fqdn string) (BlockState, error) {
	return evidence.Replay(ctx, ev, "host:"+fqdn, func(evs []evidence.Event) (BlockState, error) {
		s := BlockState{FQDN: fqdn}
		for _, e := range evs {
			var err error
			s, err = ApplyBlockEvent(s, e)
			if err != nil {
				return BlockState{}, err
			}
		}
		return s, nil
	})
}

type KeyState struct {
	FQDN        string
	Trusted     bool
	Fingerprint string
	By          string
}

func ApplyKeyEvent(s KeyState, ev evidence.Event) (KeyState, error) {
	switch ev.Type {
	case evidence.HostKeyTrusted:
		var d evidence.HostKeyData
		if err := json.Unmarshal(ev.Data, &d); err != nil {
			return s, err
		}
		s.Trusted, s.Fingerprint, s.By = true, d.Fingerprint, d.By
	case evidence.HostKeyChanged:
		var d evidence.HostKeyData
		if err := json.Unmarshal(ev.Data, &d); err != nil {
			return s, err
		}
		// log_only: ключ принимается политикой; block: принятие только админом
		if d.Action == "accepted_by_policy" || d.By == "admin" {
			s.Trusted, s.Fingerprint = true, d.Fingerprint
		}
	default:
		// прочие события не меняют доверие ключу
	}
	return s, nil
}

func ReplayKey(ctx context.Context, ev evidence.Store, fqdn string) (KeyState, error) {
	return evidence.Replay(ctx, ev, "host:"+fqdn, func(evs []evidence.Event) (KeyState, error) {
		s := KeyState{FQDN: fqdn}
		for _, e := range evs {
			var err error
			s, err = ApplyKeyEvent(s, e)
			if err != nil {
				return KeyState{}, err
			}
		}
		return s, nil
	})
}
