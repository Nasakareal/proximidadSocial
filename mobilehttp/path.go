package mobilehttp

import "strings"

func IsPath(path string) bool {
	return strings.HasPrefix(path, "/api/v1/")
}
