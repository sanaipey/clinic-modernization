package logging

import (
	"bytes"
	"encoding/json"
	"strings"
	"testing"
)

func TestNew_LevelFiltering(t *testing.T) {
	tests := []struct {
		name          string
		level         string
		wantDebugSeen bool
		wantInfoSeen  bool
	}{
		{name: "debug level logs debug and above", level: "debug", wantDebugSeen: true, wantInfoSeen: true},
		{name: "info level filters debug", level: "info", wantDebugSeen: false, wantInfoSeen: true},
		{name: "warn level filters debug and info", level: "warn", wantDebugSeen: false, wantInfoSeen: false},
		{name: "error level filters debug and info", level: "error", wantDebugSeen: false, wantInfoSeen: false},
		{name: "unknown level defaults to info", level: "bogus", wantDebugSeen: false, wantInfoSeen: true},
		{name: "empty level defaults to info", level: "", wantDebugSeen: false, wantInfoSeen: true},
	}

	for _, tc := range tests {
		t.Run(tc.name, func(t *testing.T) {
			var buf bytes.Buffer
			logger := New(tc.level, &buf)

			logger.Debug("debug message")
			logger.Info("info message")

			out := buf.String()
			gotDebugSeen := strings.Contains(out, "debug message")
			gotInfoSeen := strings.Contains(out, "info message")

			if gotDebugSeen != tc.wantDebugSeen {
				t.Errorf("debug message present = %v, want %v (output: %s)", gotDebugSeen, tc.wantDebugSeen, out)
			}
			if gotInfoSeen != tc.wantInfoSeen {
				t.Errorf("info message present = %v, want %v (output: %s)", gotInfoSeen, tc.wantInfoSeen, out)
			}
		})
	}
}

func TestNew_EmitsJSONWithServiceField(t *testing.T) {
	var buf bytes.Buffer
	logger := New("info", &buf)

	logger.Info("hello")

	line := strings.TrimSpace(buf.String())
	var entry map[string]any
	if err := json.Unmarshal([]byte(line), &entry); err != nil {
		t.Fatalf("expected valid JSON log line, got error %v for line: %s", err, line)
	}

	if got, want := entry["service"], "workbench-api"; got != want {
		t.Errorf("service field = %v, want %v", got, want)
	}
	if got, want := entry["msg"], "hello"; got != want {
		t.Errorf("msg field = %v, want %v", got, want)
	}
}
