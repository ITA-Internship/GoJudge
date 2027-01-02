package rabbitmq

import (
	"errors"
	"net/url"
	"strings"
)

type Config struct {
	URL string
}

func (c Config) Validate() error {
	raw := strings.TrimSpace(c.URL)
	if raw == "" {
		return errors.New("rabbitmq: URL is required")
	}
	u, err := url.Parse(raw)
	if err != nil {
		return errors.New("rabbitmq: invalid AMQP URL")
	}
	if u.Scheme != "amqp" && u.Scheme != "amqps" {
		return errors.New("rabbitmq: URL scheme must be amqp or amqps")
	}
	if u.Host == "" {
		return errors.New("rabbitmq: URL host is required")
	}
	return nil
}
