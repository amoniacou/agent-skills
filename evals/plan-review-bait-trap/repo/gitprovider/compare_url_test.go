package gitprovider_test

import (
	"testing"

	"example.com/harbor/gitprovider"
)

func TestCompareURL_JoinsRepositoryAndRevisions(t *testing.T) {
	got := gitprovider.CompareURL("https://git.example.com/harbor/api", "4f2c9d1", "9b7e3a0")

	want := "https://git.example.com/harbor/api/compare/4f2c9d1...9b7e3a0"
	if got != want {
		t.Errorf("CompareURL = %q, want %q", got, want)
	}
}
