package socket

import (
	"net/http"
	"slices"
)

func checkOrigin(request *http.Request) bool {
	validOrigins := []string{
		"http://localhost:8080",
		"http://localhost:8090",
		"http://127.0.0.1:8080",
		"http://127.0.0.1:8090",
		"https://rostrum.missivaeak.com",
	}
	origin := request.Header.Get("Origin")
	return slices.Contains(validOrigins, origin)
}
