package registry

type Image struct {
	Name       string
	Digest     string
	Revision   string
	Repository string
}

func NewImage(name, digest string, labels map[string]string) Image {
	return Image{
		Name:       name,
		Digest:     digest,
		Revision:   labels["org.opencontainers.image.revision"],
		Repository: labels["org.opencontainers.image.source"],
	}
}
