package evidence

import (
	"crypto/sha256"
	"encoding/hex"
	"errors"
	"fmt"
)

// ErrCorrupted — нарушение цепочки хэшей/последовательности (AC-FS-20).
var ErrCorrupted = errors.New("evidence: chain corrupted")

// ComputeHash — SHA-256 канонического JSON события без поля hash.
func ComputeHash(e Event) (string, error) {
	tmp := e
	tmp.Hash = ""
	b, err := Canonical(tmp)
	if err != nil {
		return "", err
	}
	sum := sha256.Sum256(b)
	return hex.EncodeToString(sum[:]), nil
}

// VerifyChain проверяет монотонность seq, prev_hash и пересчёт hash.
// Генезис: prev_hash первого события = "" (docs/05 §1).
func VerifyChain(events []Event) error {
	prev := ""
	for i, e := range events {
		if e.Seq != int64(i+1) {
			return fmt.Errorf("%w: stream %s seq %d at position %d", ErrCorrupted, e.Stream, e.Seq, i)
		}
		if e.PrevHash != prev {
			return fmt.Errorf("%w: stream %s seq %d prev_hash mismatch", ErrCorrupted, e.Stream, e.Seq)
		}
		want, err := ComputeHash(e)
		if err != nil {
			return err
		}
		if e.Hash != want {
			return fmt.Errorf("%w: stream %s seq %d hash mismatch", ErrCorrupted, e.Stream, e.Seq)
		}
		prev = e.Hash
	}
	return nil
}
