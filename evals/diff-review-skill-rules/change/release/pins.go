package release

type MissingDigestError struct {
	Image string
}

func (e *MissingDigestError) Error() string {
	return "missing digest for image " + e.Image
}

func (c *Channel) CheckDigests() error {
	for _, pin := range c.pins {
		if pin.Digest == "" {
			return &MissingDigestError{Image: pin.Image}
		}
	}
	return nil
}
