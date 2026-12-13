package git

import "testing"

func TestParseRevListCount(t *testing.T) {
	tests := []struct {
		input string
		want  int
		ok    bool
	}{
		{"0", 0, true},
		{"3", 3, true},
		{" 5\n", 5, true},
		{"", 0, false},
		{"-1", 0, false},
		{"abc", 0, false},
	}

	for _, tt := range tests {
		got, ok := parseRevListCount(tt.input)
		if got != tt.want || ok != tt.ok {
			t.Errorf("parseRevListCount(%q) = (%d, %v), want (%d, %v)", tt.input, got, ok, tt.want, tt.ok)
		}
	}
}
