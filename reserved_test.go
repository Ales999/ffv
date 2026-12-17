package main

import (
	"bytes"
	"os"
	"path/filepath"
	"testing"
)

func writeReserveFile(t *testing.T, content string) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "reserve.txt")
	if err := os.WriteFile(path, []byte(content), 0o600); err != nil {
		t.Fatalf("write reserve file: %v", err)
	}
	return path
}

func TestParseReserveLine(t *testing.T) {
	tests := []struct {
		name    string
		line    string
		wantOK  bool
		wantIDs []int
	}{
		{name: "single id", line: "1100", wantOK: true, wantIDs: []int{1100}},
		{name: "range with spaces", line: "30 - 50", wantOK: true, wantIDs: []int{30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50}},
		{name: "range without spaces", line: "30-50", wantOK: true, wantIDs: []int{30, 31, 32, 33, 34, 35, 36, 37, 38, 39, 40, 41, 42, 43, 44, 45, 46, 47, 48, 49, 50}},
		{name: "range with inner spaces", line: " 100 - 102 ", wantOK: true, wantIDs: []int{100, 101, 102}},
		{name: "single id range", line: "7 - 7", wantOK: true, wantIDs: []int{7}},
		{name: "lower bound", line: "1", wantOK: true, wantIDs: []int{1}},
		{name: "upper bound", line: "4094", wantOK: true, wantIDs: []int{4094}},
		{name: "garbage", line: "abc", wantOK: false},
		{name: "garbage in range", line: "10 - x", wantOK: false},
		{name: "too many parts", line: "1 - 2 - 3", wantOK: false},
		{name: "below range", line: "0", wantOK: false},
		{name: "above range", line: "4095", wantOK: false},
		{name: "range above range", line: "4090 - 5000", wantOK: false},
		{name: "reversed range", line: "60 - 50", wantOK: false},
		{name: "negative", line: "-5", wantOK: false},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			ids, ok := parseReserveLine(tt.line)
			if ok != tt.wantOK {
				t.Fatalf("parseReserveLine(%q) ok = %v, want %v", tt.line, ok, tt.wantOK)
			}
			if !ok {
				return
			}
			if len(ids) != len(tt.wantIDs) {
				t.Fatalf("parseReserveLine(%q) returned %d ids, want %d", tt.line, len(ids), len(tt.wantIDs))
			}
			for i, id := range ids {
				if id != tt.wantIDs[i] {
					t.Errorf("ids[%d] = %d, want %d", i, id, tt.wantIDs[i])
				}
			}
		})
	}
}

func TestLoadReservedVlans(t *testing.T) {
	tests := []struct {
		name       string
		content    string
		wantIDs    []int
		wantWarned bool
	}{
		{
			name:    "example from task",
			content: "1100\n30 - 50\n1251\n1600 - 1699\n",
			wantIDs: append(
				append([]int{1100}, rangeIDs(30, 50)...),
				append([]int{1251}, rangeIDs(1600, 1699)...)...,
			),
		},
		{
			name:    "comments and empty lines skipped",
			content: "# comment\n\n  \n100\n#101\n",
			wantIDs: []int{100},
		},
		{
			name:       "bad lines skipped with warning",
			content:    "100\nabc\n200 - 100\n300\n",
			wantIDs:    []int{100, 300},
			wantWarned: true,
		},
		{
			name:    "duplicates removed",
			content: "100\n100\n30 - 32\n",
			wantIDs: []int{100, 30, 31, 32},
		},
		{
			name:    "empty file",
			content: "",
			wantIDs: nil,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeReserveFile(t, tt.content)
			var warn bytes.Buffer
			got, err := loadReservedVlans(path, &warn)
			if err != nil {
				t.Fatalf("loadReservedVlans() error = %v", err)
			}
			if len(got) != len(tt.wantIDs) {
				t.Fatalf("loadReservedVlans() returned %d vlans, want %d", len(got), len(tt.wantIDs))
			}
			for i, v := range got {
				if v.GetId() != tt.wantIDs[i] {
					t.Errorf("vlan[%d].id = %d, want %d", i, v.GetId(), tt.wantIDs[i])
				}
				if v.GetName() != reserveName {
					t.Errorf("vlan[%d].name = %q, want %q", i, v.GetName(), reserveName)
				}
			}
			if tt.wantWarned && warn.Len() == 0 {
				t.Error("expected warning on stderr, got none")
			}
			if !tt.wantWarned && warn.Len() > 0 {
				t.Errorf("unexpected warning: %s", warn.String())
			}
		})
	}
}

func TestLoadReservedVlansMissingFile(t *testing.T) {
	path := filepath.Join(t.TempDir(), "no-such-file.txt")
	_, err := loadReservedVlans(path, &bytes.Buffer{})
	if err == nil {
		t.Fatal("loadReservedVlans() on missing file must return error")
	}
}

func rangeIDs(start, stop int) []int {
	ids := make([]int, 0, stop-start+1)
	for id := start; id <= stop; id++ {
		ids = append(ids, id)
	}
	return ids
}
