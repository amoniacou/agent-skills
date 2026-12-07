package deploy

type Change struct {
	Service string
	From    string
	To      string
}

type Deploy struct {
	Channel string
	Changes []Change
}

func NewDeploy(channel string, current, next []Pin) (Deploy, bool) {
	if hasSamePins(current, next) {
		return Deploy{}, false
	}
	digests := digestsByService(current)
	deploy := Deploy{Channel: channel}
	for _, pin := range next {
		if digests[pin.Service] == pin.Digest {
			continue
		}
		deploy.Changes = append(deploy.Changes, Change{Service: pin.Service, From: digests[pin.Service], To: pin.Digest})
	}
	return deploy, true
}
