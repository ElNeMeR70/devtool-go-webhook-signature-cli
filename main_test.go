package main

import "testing"

func TestAnalyze(t *testing.T) {
	rep := Analyze("line1\nline2")
	if rep.Tool != "devtool-go-webhook-signature-cli" {
		t.Fatalf("unexpected tool: %s", rep.Tool)
	}
	if rep.LineCount != 2 || len(rep.SHA256Short) != 16 {
		t.Fatalf("unexpected metrics: %+v", rep)
	}
}
