package main

import (
	"net/url"
	"strings"
)

func tidyAddress(address string) string {
	parsed, err := url.Parse(address)
	if err != nil {
		return address
	}

	parsed.Host = strings.ToLower(parsed.Host)
	parsed.Fragment = ""

	if strings.HasSuffix(parsed.Path, "/index.html") {
		parsed.Path = strings.TrimSuffix(parsed.Path, "index.html")
	}

	if parsed.Path == "" {
		parsed.Path = "/"
	}

	return parsed.String()
}
