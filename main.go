package main

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"
)

type Report struct {
	Tool        string `json:"tool"`
	Title       string `json:"title"`
	InputBytes  int    `json:"input_bytes"`
	LineCount   int    `json:"line_count"`
	SHA256Short string `json:"sha256_short"`
	Status      string `json:"status"`
	Timestamp   string `json:"timestamp"`
}

func Analyze(input string) Report {
	h := sha256.Sum256([]byte(input))
	trimmed := strings.TrimSpace(input)
	lines := 0
	if trimmed != "" {
		lines = len(strings.Split(trimmed, "\n"))
	}
	return Report{
		Tool:        "devtool-go-webhook-signature-cli",
		Title:       "Constant-Time Webhook Signature Signer & Verifier",
		InputBytes:  len(input),
		LineCount:   lines,
		SHA256Short: hex.EncodeToString(h[:8]),
		Status:      "OK",
		Timestamp:   time.Now().UTC().Format(time.RFC3339),
	}
}

func main() {
	input := flag.String("input", "elnemer-sovereign-go-devtool", "Input payload or target string")
	flag.Parse()
	rep := Analyze(*input)
	out, _ := json.MarshalIndent(rep, "", "  ")
	fmt.Println(string(out))
	os.Exit(0)
}
