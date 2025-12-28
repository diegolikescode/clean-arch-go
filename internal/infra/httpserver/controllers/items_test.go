package controllers

import (
	"testing"
)

// NOTE: table driven tests
func TestParseRequestedIDs(t *testing.T) {
	tests := []struct {
		name            string
		input           string
		expectedIDs     []string
		expectedInvalid []string
	}{
		{
			name:            "valid single ID",
			input:           "1",
			expectedIDs:     []string{"1"},
			expectedInvalid: []string{},
		},
		{
			name:            "valid multiple IDs",
			input:           "1,2,3",
			expectedIDs:     []string{"1", "2", "3"},
			expectedInvalid: []string{},
		},
		{
			name:            "IDs with spaces",
			input:           "1, 2, 3",
			expectedIDs:     []string{"1", "2", "3"},
			expectedInvalid: []string{},
		},
		{
			name:            "duplicate IDs",
			input:           "1,2,2,3,1",
			expectedIDs:     []string{"1", "2", "3"},
			expectedInvalid: []string{},
		},
		{
			name:            "empty strings",
			input:           "1,,2",
			expectedIDs:     []string{"1", "2"},
			expectedInvalid: []string{""},
		},
		{
			name:            "negative numbers",
			input:           "1,-2,3",
			expectedIDs:     []string{"1", "3"},
			expectedInvalid: []string{"-2"},
		},
		{
			name:            "non-numeric values",
			input:           "1,abc,3",
			expectedIDs:     []string{"1", "3"},
			expectedInvalid: []string{"abc"},
		},
		{
			name:            "mixed invalid values",
			input:           "1,,-2,abc,3",
			expectedIDs:     []string{"1", "3"},
			expectedInvalid: []string{"", "-2", "abc"},
		},
		{
			name:            "all invalid",
			input:           "abc,xyz,-1",
			expectedIDs:     []string{},
			expectedInvalid: []string{"abc", "xyz", "-1"},
		},
	}

	ic := &ItemsController{}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			gotIDs, gotInvalid := ic.parseRequestedIDs(tt.input)

			if len(gotIDs) != len(tt.expectedIDs) {
				t.Errorf("got %d valid IDs, expected %d. got=%v, expected=%v",
					len(gotIDs), len(tt.expectedIDs), gotIDs, tt.expectedIDs)
			}
			for i, id := range gotIDs {
				if i >= len(tt.expectedIDs) || id != tt.expectedIDs[i] {
					t.Errorf("valid IDs mismatch at index %d: got=%v, expected=%v",
						i, gotIDs, tt.expectedIDs)
					break
				}
			}

			if len(gotInvalid) != len(tt.expectedInvalid) {
				t.Errorf("got %d invalid IDs, expected %d. got=%v, expected=%v",
					len(gotInvalid), len(tt.expectedInvalid), gotInvalid, tt.expectedInvalid)
			}
			for i, id := range gotInvalid {
				if i >= len(tt.expectedInvalid) || id != tt.expectedInvalid[i] {
					t.Errorf("invalid IDs mismatch at index %d: got=%v, expected=%v",
						i, gotInvalid, tt.expectedInvalid)
					break
				}
			}
		})
	}
}
