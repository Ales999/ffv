package main

import (
	"testing"

	"github.com/ales999/ffv/utils"
)

func TestGenerateRange(t *testing.T) {
	tests := []struct {
		name     string
		used     []int
		unique   bool
		expected []FreeRange
	}{
		{
			name:   "empty slice, only reserved VLANs busy",
			used:   []int{},
			unique: false,
			expected: []FreeRange{
				{start: 2, stop: 1001},
				{start: 1006, stop: 4094},
			},
		},
		{
			name: "all VLANs busy",
			used: func() []int {
				var ids []int
				for i := 1; i <= 4094; i++ {
					ids = append(ids, i)
				}
				return ids
			}(),
			unique:   false,
			expected: []FreeRange{},
		},
		{
			name:   "hole in the middle",
			used:   []int{1, 10, 20},
			unique: false,
			expected: []FreeRange{
				{start: 2, stop: 9},
				{start: 11, stop: 19},
				{start: 21, stop: 1001},
				{start: 1006, stop: 4094},
			},
		},
		{
			name:   "hole before first used",
			used:   []int{5, 10},
			unique: false,
			expected: []FreeRange{
				{start: 2, stop: 4},
				{start: 6, stop: 9},
				{start: 11, stop: 1001},
				{start: 1006, stop: 4094},
			},
		},
		{
			name:   "unsorted input",
			used:   []int{20, 2, 10},
			unique: false,
			expected: []FreeRange{
				{start: 3, stop: 9},
				{start: 11, stop: 19},
				{start: 21, stop: 1001},
				{start: 1006, stop: 4094},
			},
		},
		{
			name:   "duplicates with unique=true",
			used:   []int{5, 5, 10, 10},
			unique: true,
			expected: []FreeRange{
				{start: 2, stop: 4},
				{start: 6, stop: 9},
				{start: 11, stop: 1001},
				{start: 1006, stop: 4094},
			},
		},
		{
			name:   "duplicates with unique=false",
			used:   []int{5, 5, 10, 10},
			unique: false,
			expected: []FreeRange{
				{start: 2, stop: 4},
				{start: 6, stop: 9},
				{start: 11, stop: 1001},
				{start: 1006, stop: 4094},
			},
		},
		{
			name:   "reserved VLANs missing from switch output",
			used:   []int{500},
			unique: false,
			expected: []FreeRange{
				{start: 2, stop: 499},
				{start: 501, stop: 1001},
				{start: 1006, stop: 4094},
			},
		},
		{
			name:   "VLAN 4094 used, no trailing range",
			used:   []int{4094},
			unique: false,
			expected: []FreeRange{
				{start: 2, stop: 1001},
				{start: 1006, stop: 4093},
			},
		},
		{
			name: "reserved from file is accounted",
			used: func() []int {
				var ids []int
				ids = append(ids, 500)
				ids = append(ids, rangeIDs(30, 50)...)
				ids = append(ids, 1100)
				return ids
			}(),
			unique: true,
			expected: []FreeRange{
				{start: 2, stop: 29},
				{start: 51, stop: 499},
				{start: 501, stop: 1001},
				{start: 1006, stop: 1099},
				{start: 1101, stop: 4094},
			},
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			var vlans []utils.VlanLineData
			for _, id := range tt.used {
				vlans = append(vlans, *utils.NewVlanLineData(id, ""))
			}
			result := GenerateRange(vlans, tt.unique)
			if len(result) != len(tt.expected) {
				t.Errorf("GenerateRange() returned %d ranges, want %d", len(result), len(tt.expected))
				for i, r := range result {
					t.Errorf("  result[%d] = %d-%d", i, r.start, r.stop)
				}
				return
			}
			for i, exp := range tt.expected {
				if result[i].start != exp.start || result[i].stop != exp.stop {
					t.Errorf("range[%d] = %d-%d, want %d-%d",
						i, result[i].start, result[i].stop, exp.start, exp.stop)
				}
			}
		})
	}
}
