package jobexec

import (
	"testing"

	"github.com/robert-patrick-texas/karvi/dispatch"
	"github.com/robert-patrick-texas/karvi/executionplan"
	"github.com/robert-patrick-texas/karvi/internal/errorcodes"
	"github.com/robert-patrick-texas/karvi/internal/executor"
)

// TestStopCause: a device the job never started says what stopped the run,
// with the counts at the stop; never its code again.
func TestStopCause(t *testing.T) {
	work := func(name string) executor.Work {
		return executor.Work{Target: executionplan.ExecutionTarget{Device: executionplan.DeviceProjection{CanonicalName: name}}}
	}
	keys := []string{"host_key_changed", "host_key_changed_during_enrollment", "host_key_revoked"}
	results := []dispatch.Result{
		{Task: dispatch.Task{Value: work("rtr1")}, Success: false, ErrorCode: "ssh_process_failed"},
		{Task: dispatch.Task{Value: work("rtr2")}, Success: false, ErrorCode: "host_key_revoked"},
		{Task: dispatch.Task{Value: work("rtr3")}, Success: false, ErrorCode: "host_key_changed"},
	}
	for _, tc := range []struct {
		reason string
		s      dispatch.Summary
		p      dispatch.Plan
		want   string
	}{
		{"halt_error_count", dispatch.Summary{StopFailed: 2, StopEnded: 5}, dispatch.Plan{HaltErrorCount: 2}, "run stopped: 2 failed"},
		{"halt_error_percent", dispatch.Summary{StopFailed: 1, StopEnded: 3}, dispatch.Plan{HaltErrorPercent: 30}, "run stopped: 1 of 3 failed, limit 30%"},
		{"wave_gate_error_count", dispatch.Summary{StopFailed: 3, StopEnded: 4, Waves: 2}, dispatch.Plan{WaveGateErrorCount: 2}, "run stopped: 3 of 4 failed in wave 2, limit 2"},
		{"wave_gate_error_percent", dispatch.Summary{StopFailed: 1, StopEnded: 2, Waves: 1}, dispatch.Plan{WaveGateErrorPercent: 50}, "run stopped: 1 of 2 failed in wave 1, limit 50%"},
		{"halt_host_key_mismatch", dispatch.Summary{Results: results}, dispatch.Plan{HaltErrorCodes: keys}, "run stopped: host_key_revoked on rtr2"},
		{"halt_invalid_dispatch_mode", dispatch.Summary{}, dispatch.Plan{Mode: "zigzag"}, `dispatch mode "zigzag" is not serial, parallel, or wave`},
		{"run_halted", dispatch.Summary{}, dispatch.Plan{}, "run stopped"},
	} {
		if got := errorcodes.Text(stopCause(tc.reason, tc.s, tc.p)); got != tc.want {
			t.Errorf("%s: %q, want %q", tc.reason, got, tc.want)
		}
	}
}
