package traefik_redirect

import (
	"context"
	"fmt"
	"net/http"
)

type Config struct {
	Header string `json:"header,omitempty" yaml:"header,omitempty"`
}

func CreateConfig() *Config {
	return &Config {
		Header: "authtoken",
	}
}

type Auth struct {
	next http.Handler
	header string
	name string
}

func New(ctx context.Context, next http.Handler, config *Config, name string) (http.Handler, error) {
	if (len(config.Header) == 0) {
		return nil, fmt.Errorf("header cannot be empty")
	}

	return &Auth {
		header: config.Header,
		next: next,
		name: name,
	}, nil
}

func (a *Auth) ServeHTTP(rw http.ResponseWriter, req *http.Request) {
	authtoken := false

	for _, cookie := range req.Cookies() {
		if cookie.Name == "authtoken" {
			authtoken = true
		}
	}

	rw.Header().Set("X-Redirect401", "Enabled")

	if !authtoken {
		rw.Header().Set("Location", "/api/Login")
		rw.WriteHeader(http.StatusMovedPermanently)
		return
	}

	a.next.ServeHTTP(rw, req)
}
