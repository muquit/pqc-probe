package main

import (
	"testing"

	"github.com/muquit/pqc-probe/probe"
)

func TestExitCode(t *testing.T) {
	pq := &probe.Result{Verdict: probe.VerdictPQ}
	noPQ := &probe.Result{Verdict: probe.VerdictNoPQ}
	failed := &probe.Result{Verdict: probe.VerdictError}
	groupFailed := &probe.Result{
		Verdict: probe.VerdictPQ,
		Groups:  []probe.GroupResult{{Group: "P-256", Error: "context deadline exceeded"}},
	}
	tests := []struct {
		name    string
		results []*probe.Result
		want    int
	}{
		{"all PQ", []*probe.Result{pq, pq}, 0},
		{"no PQ", []*probe.Result{pq, noPQ}, 1},
		{"target error", []*probe.Result{noPQ, failed}, 2},
		{"group error after PQ verdict", []*probe.Result{groupFailed}, 2},
		{"group error takes priority", []*probe.Result{noPQ, groupFailed}, 2},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := exitCode(tt.results); got != tt.want {
				t.Errorf("exitCode = %d, want %d", got, tt.want)
			}
		})
	}
}
