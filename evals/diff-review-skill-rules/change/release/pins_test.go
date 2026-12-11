package release_test

import (
	"errors"
	"testing"

	"example.com/channels/release"
)

func TestChannelCheckDigests(t *testing.T) {
	tests := []struct {
		name      string
		pins      []release.Pin
		wantImage string
	}{
		{
			name: "accepts pins with digests",
			pins: []release.Pin{
				{Image: "api", Digest: "sha256:aa"},
				{Image: "worker", Digest: "sha256:bb"},
			},
		},
		{
			name: "names the first image without a digest",
			pins: []release.Pin{
				{Image: "api", Digest: "sha256:aa"},
				{Image: "worker"},
				{Image: "cron"},
			},
			wantImage: "worker",
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := release.NewChannel("stable", tt.pins).CheckDigests()
			if tt.wantImage == "" {
				if err != nil {
					t.Fatalf("CheckDigests() = %v, want nil", err)
				}
				return
			}
			var missing *release.MissingDigestError
			if !errors.As(err, &missing) {
				t.Fatalf("CheckDigests() = %v, want a MissingDigestError", err)
			}
			if missing.Image != tt.wantImage {
				t.Fatalf("Image = %q, want %q", missing.Image, tt.wantImage)
			}
		})
	}
}
