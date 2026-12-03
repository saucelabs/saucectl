package job

import (
	"encoding/json"
	"testing"
)

// The RDC native composer reads crash reporting from "crash_reporting", for both platforms.
func TestCrashReportingIsSentAsCrashReporting(t *testing.T) {
	enabled := true
	got, err := json.Marshal(AppSettings{
		Instrumentation: Instrumentation{CrashReporting: &enabled},
		Resigning:       Resigning{CrashReporting: &enabled},
	})
	if err != nil {
		t.Fatal(err)
	}

	want := `{"instrumentation":{"crash_reporting":true},"resigning":{"crash_reporting":true}}`
	if string(got) != want {
		t.Errorf("got %s, want %s", got, want)
	}
}
