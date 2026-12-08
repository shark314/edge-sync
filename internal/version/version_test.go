package version

import "testing"

func TestString(t *testing.T) {
	if String() == "" {
		t.Fatal("version string is empty")
	}
	if Module == "" {
		t.Fatal("module path is empty")
	}
}
