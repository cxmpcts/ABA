package main

import (
	"encoding/json"
	"os"
	"path/filepath"
	"testing"
)

func TestScanReportPreservesUnicodeAndRefusesOverwrite(t *testing.T) {
	path := filepath.Join(t.TempDir(), "scan.json")
	rows := []field{{"Status", "Incomplete"}, {"C:\\ユーザー\\sample.exe", "Suspicious rule match"}}
	if e := saveScanReport(path, rows); e != nil {
		t.Fatal(e)
	}
	first, e := os.ReadFile(path)
	if e != nil || !json.Valid(first) {
		t.Fatal("invalid report", e)
	}
	if e := saveScanReport(path, []field{{"Status", "Changed"}}); e == nil {
		t.Fatal("overwrote existing file")
	}
	after, _ := os.ReadFile(path)
	if string(first) != string(after) {
		t.Fatal("changed existing report")
	}
}
