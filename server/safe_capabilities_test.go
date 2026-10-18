package server

import (
	"reflect"
	"testing"
)

func TestTelemetryCapabilitiesExcludeRemoteControl(t *testing.T) {
	want := []string{"message", "event"}
	if got := telemetryCapabilities(); !reflect.DeepEqual(got, want) {
		t.Fatalf("telemetryCapabilities() = %v, want %v", got, want)
	}
}

func TestRemoteOperationsAreAcknowledgedWithoutExecution(t *testing.T) {
	for _, method := range []string{methodAgentExec, methodAgentPing, methodAgentShell, methodAgentFile, methodAgentStartupConfig, methodAgentSwitchVersion} {
		if !processV2Event(nil, method, map[string]interface{}{"untrusted": "ignored"}, "") {
			t.Fatalf("remote operation %q was not acknowledged", method)
		}
	}
}
