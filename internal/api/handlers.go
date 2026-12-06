package api

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type Probes struct{}

func (Probes) GetHealthz(w http.ResponseWriter, r *http.Request) {
	w.WriteHeader(http.StatusOK)
	fmt.Fprintln(w, "ok")
}

// GetReadyz: M0 — внешние проверки готовности (AD/БД/ansible) не реализованы,
// ответ честно unknown, а не «зелёный» (принцип 4, docs/06 §3).
func (Probes) GetReadyz(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "application/problem+json")
	w.WriteHeader(http.StatusServiceUnavailable)
	reason := "readiness checks (AD, DB, ansible) are not implemented until M1-M3"
	problem := Problem{
		Code:   "unknown",
		Reason: &reason,
		Known:  &[]string{"configuration is valid", "process is running"},
	}
	if err := json.NewEncoder(w).Encode(problem); err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}
