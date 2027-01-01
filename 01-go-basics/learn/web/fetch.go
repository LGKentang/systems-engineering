package web

import (
	"net/http"
)

func Fetch(url string) (*http.Response, error) {
	var response, err = http.Get(url)

	return response, err
}
