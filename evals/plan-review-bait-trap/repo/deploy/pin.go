package deploy

import (
	"cmp"
	"slices"

	"example.com/harbor/registry"
)

type Pin struct {
	Service string
	Digest  string
}

func NewPins(images map[string]registry.Image) []Pin {
	pins := make([]Pin, 0, len(images))
	for service, image := range images {
		pins = append(pins, Pin{Service: service, Digest: image.Digest})
	}
	slices.SortFunc(pins, func(a, b Pin) int {
		return cmp.Compare(a.Service, b.Service)
	})
	return pins
}

func hasSamePins(current, next []Pin) bool {
	if len(current) != len(next) {
		return false
	}
	digests := digestsByService(current)
	for _, pin := range next {
		digest, found := digests[pin.Service]
		if !found || digest != pin.Digest {
			return false
		}
	}
	return true
}

func digestsByService(pins []Pin) map[string]string {
	digests := make(map[string]string, len(pins))
	for _, pin := range pins {
		digests[pin.Service] = pin.Digest
	}
	return digests
}
