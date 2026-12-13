package git

import "testing"

func TestTrimCommandOutputPreservesLeadingSpaces(t *testing.T) {
	got := trimCommandOutput(" M config.yml\n M other.txt\n")
	want := " M config.yml\n M other.txt"
	if got != want {
		t.Fatalf("trimCommandOutput() = %q, want %q", got, want)
	}
}

func TestTrimCommandOutputRemovesTrailingNewlines(t *testing.T) {
	got := trimCommandOutput("hello\n\r\n")
	if got != "hello" {
		t.Fatalf("trimCommandOutput() = %q, want %q", got, "hello")
	}
}
