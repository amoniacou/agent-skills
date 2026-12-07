package registry_test

import (
	"testing"

	"example.com/harbor/registry"
)

func TestNewImage_ReadsRevisionAndRepositoryFromLabels(t *testing.T) {
	got := registry.NewImage("harbor/api", "sha256:a1", map[string]string{
		"org.opencontainers.image.revision": "4f2c9d1",
		"org.opencontainers.image.source":   "https://git.example.com/harbor/api",
	})

	want := registry.Image{
		Name:       "harbor/api",
		Digest:     "sha256:a1",
		Revision:   "4f2c9d1",
		Repository: "https://git.example.com/harbor/api",
	}
	if got != want {
		t.Errorf("NewImage = %+v, want %+v", got, want)
	}
}

func TestNewImage_EmptyRevisionWithoutLabels(t *testing.T) {
	got := registry.NewImage("harbor/api", "sha256:a1", nil)

	want := registry.Image{Name: "harbor/api", Digest: "sha256:a1"}
	if got != want {
		t.Errorf("NewImage = %+v, want %+v", got, want)
	}
}
