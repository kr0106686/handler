package handler

import (
	"net/http"
)

func NewTemplateHandler() http.Handler {
	// f := filer.New()
	// p := page.NewPageHandler(f)

	mux := http.NewServeMux()
	// mux.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("/static"))))
	// mux.HandleFunc("/", p.Home)
	// mux.HandleFunc("/omok", p.Omok)
	// mux.HandleFunc("/login", p.Login)

	return mux
}
