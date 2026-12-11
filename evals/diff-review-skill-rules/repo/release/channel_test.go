package release_test

import (
	"testing"

	"example.com/channels/release"
)

func TestChannelName(t *testing.T) {
	channel := release.NewChannel("stable", nil)
	if channel.Name() != "stable" {
		t.Fatalf("Name() = %q, want %q", channel.Name(), "stable")
	}
}

func TestChannelValidate(t *testing.T) {
	if err := release.NewChannel("stable", nil).Validate(); err != nil {
		t.Fatalf("Validate() = %v, want nil", err)
	}
	if err := release.NewChannel("", nil).Validate(); err == nil {
		t.Fatal("Validate() = nil, want an error for a channel without a name")
	}
}
