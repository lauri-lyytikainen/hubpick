package config

import (
	"errors"
	"os"
	"strings"
)

var ErrNoToken = errors.New("no GitHub token found")

func Token() (token, source string, err error) {
	for _, env := range []string{"GH_TOKEN", "GITHUB_TOKEN"} {
		if t := strings.TrimSpace(os.Getenv(env)); t != "" {
			return t, env, nil
		}
	}

	if t, err := ghAuthToken(); err == nil && t != "" {
		return t, "gh auth token", nil
	}
	return "", "", ErrNoToken
}

func ghAuthToken() (string, error) {
	// TODO Needs immplementation to use gh cli
	return "", nil
}
