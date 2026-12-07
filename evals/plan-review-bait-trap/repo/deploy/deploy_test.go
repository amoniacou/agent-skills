package deploy_test

import (
	"slices"
	"testing"

	"example.com/harbor/deploy"
	"example.com/harbor/registry"
)

func TestNewDeploy_ListsChangedServices(t *testing.T) {
	current := deploy.NewPins(map[string]registry.Image{
		"api":    registry.NewImage("harbor/api", "sha256:a1", nil),
		"worker": registry.NewImage("harbor/worker", "sha256:b1", nil),
		"web":    registry.NewImage("harbor/web", "sha256:c1", nil),
	})
	next := deploy.NewPins(map[string]registry.Image{
		"api":    registry.NewImage("harbor/api", "sha256:a2", nil),
		"worker": registry.NewImage("harbor/worker", "sha256:b1", nil),
		"web":    registry.NewImage("harbor/web", "sha256:c2", nil),
	})

	got, found := deploy.NewDeploy("stable", current, next)

	if !found {
		t.Fatal("NewDeploy found no deploy for changed digests")
	}
	want := []deploy.Change{
		{Service: "api", From: "sha256:a1", To: "sha256:a2"},
		{Service: "web", From: "sha256:c1", To: "sha256:c2"},
	}
	if got.Channel != "stable" || !slices.Equal(got.Changes, want) {
		t.Errorf("NewDeploy = %+v, want channel stable with changes %+v", got, want)
	}
}

func TestNewDeploy_NoDeployWhenDigestsAreSame(t *testing.T) {
	images := map[string]registry.Image{
		"api":    registry.NewImage("harbor/api", "sha256:a1", nil),
		"worker": registry.NewImage("harbor/worker", "sha256:b1", nil),
	}

	got, found := deploy.NewDeploy("stable", deploy.NewPins(images), deploy.NewPins(images))

	if found {
		t.Errorf("NewDeploy = %+v, want no deploy for the same digests", got)
	}
}
