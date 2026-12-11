package release

import "errors"

type Pin struct {
	Image  string
	Digest string
}

type Channel struct {
	name string
	pins []Pin
}

func NewChannel(name string, pins []Pin) *Channel {
	return &Channel{name: name, pins: pins}
}

func (c *Channel) Name() string {
	return c.name
}

func (c *Channel) Validate() error {
	if c.name == "" {
		return errors.New("the channel has no name")
	}
	return nil
}
