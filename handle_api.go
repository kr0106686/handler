package handler

import (
	"net/http"
)

func NewAPIHandler() http.Handler {
	// oauth := oauth2.NewOAuth2()
	// a := api.NewAPIHandler(oauth)

	mux := http.NewServeMux()
	// mux.HandleFunc("/api/auth/login/", a.Login)
	// mux.HandleFunc("/api/auth/callback/", a.Callback)
	return mux
}
