package service

import (
	"testing"
)

func TestIsError(t *testing.T) {
	tests := []struct {
		name string
		log  string
		want bool
	}{
		{name: "matches error keyword", log: "ERROR failed to connect", want: true},
		{name: "matches panic keyword", log: "panic: nil pointer dereference", want: true},
		{name: "matches fatal keyword", log: "fatal exception raised", want: true},
		{name: "matches refused keyword", log: "dial tcp: connection refused", want: true},
		{name: "matches timeout keyword", log: "request timeout after 30s", want: true},
		{name: "ignores non error log", log: "INFO server started successfully", want: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := isError(tt.log); got != tt.want {
				t.Fatalf("isError(%q) = %v, want %v", tt.log, got, tt.want)
			}
		})
	}
}

func TestAnalyseLogsReturnsFalseForNonErrorLog(t *testing.T) {
	fix, found := AnalyseLogs("INFO server started successfully", nil)

	if found {
		t.Fatal("AnalyseLogs() found = true, want false for non-error log")
	}

	if fix == nil {
		t.Fatal("AnalyseLogs() returned a nil fix")
	}

	if fix.Cause != "" || fix.Solution != "" {
		t.Fatalf("AnalyseLogs() returned %+v, want empty fix for non-error log", *fix)
	}
}

func TestProcessBuildsOfflineAnalysisForConnectionRefused(t *testing.T) {
	logs := make(chan string, 1)
	results := make(chan Analysis, 1)

	logLine := "ERROR dial tcp 127.0.0.1:5432: connection refused"
	logs <- logLine
	close(logs)

	Process(logs, results, nil)

	select {
	case got := <-results:
		if got.Message != logLine {
			t.Fatalf("Process() message = %q, want %q", got.Message, logLine)
		}
		if got.Cause != "Service inaccessible" {
			t.Fatalf("Process() cause = %q, want %q", got.Cause, "Service inaccessible")
		}
		if got.Fix != "Vérifier que le service est démarré et le port correct" {
			t.Fatalf("Process() fix = %q, want %q", got.Fix, "Vérifier que le service est démarré et le port correct")
		}
	default:
		t.Fatal("Process() did not send an analysis result")
	}
}
