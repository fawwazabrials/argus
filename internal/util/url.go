package util

import (
	"net/url"
	"strings"
)

var trackingParams = map[string]bool{
	"utm_source":   true,
	"utm_medium":   true,
	"utm_campaign": true,
	"utm_content":  true,
	"utm_term":     true,
	"ref":          true,
	"_ga":          true,
	"fbclid":       true,
	"gclid":        true,
}

func NormalizeURL(rawURL string) string {
	rawURL = strings.ToLower(rawURL)
	url, err := url.Parse(rawURL)
	if err != nil { // unparseable — hash as-is
		return strings.TrimRight(rawURL, "/")
	}

	url.Fragment = "" // strip fragment
	q := url.Query()
	for param := range trackingParams { // strip query params
		q.Del(param)
	}
	url.RawQuery = q.Encode()
	url.Path = strings.TrimRight(url.Path, "/") // strip trailing slash from path

	return url.String()
}
