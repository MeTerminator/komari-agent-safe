package cmd

import (
	"errors"
	"reflect"
	"testing"
)

func TestShutdownSavesStatisticsBeforeRestart(t *testing.T) {
	for _, stopErr := range []error{nil, errors.New("cannot save statistics")} {
		t.Run("stop="+fmtError(stopErr), func(t *testing.T) {
			var steps []string
			exitCode := -1
			shutdown := newShutdownCoordinator(func() error {
				steps = append(steps, "save statistics")
				return stopErr
			}, func(code int) {
				steps = append(steps, "exit")
				exitCode = code
			})
			shutdown.shutdown(42)
			shutdown.shutdown(0)
			if want := []string{"save statistics", "exit"}; !reflect.DeepEqual(steps, want) {
				t.Fatalf("shutdown steps = %v, want %v", steps, want)
			}
			if exitCode != 42 {
				t.Fatalf("exit code = %d, want 42", exitCode)
			}
		})
	}
}

func fmtError(err error) string {
	if err == nil {
		return "ok"
	}
	return "error"
}
