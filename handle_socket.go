package handler

import "net/http"

func NewWSHandler() http.Handler {
	mux := http.NewServeMux()

	return mux
}
