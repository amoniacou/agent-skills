package deploy_test

import (
	"slices"
	"testing"

	"example.com/harbor/deploy"
	"example.com/harbor/registry"
)

func TestNewPins_SortsByService(t *testing.T) {
	got := deploy.NewPins(map[string]registry.Image{
		"worker": registry.NewImage("harbor/worker", "sha256:b1", nil),
		"api":    registry.NewImage("harbor/api", "sha256:a1", nil),
		"web":    registry.NewImage("harbor/web", "sha256:c1", nil),
	})

	want := []deploy.Pin{
		{Service: "api", Digest: "sha256:a1"},
		{Service: "web", Digest: "sha256:c1"},
		{Service: "worker", Digest: "sha256:b1"},
	}
	if !slices.Equal(got, want) {
		t.Errorf("NewPins = %+v, want %+v", got, want)
	}
}
