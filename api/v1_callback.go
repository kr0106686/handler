package api

import (
	"net/http"
)

func (h *Handler) Callback(w http.ResponseWriter, r *http.Request) {
	// providerName := path.Base(r.URL.Path)
	// u, err := h.oauth.AuthCodeURL(providerName)
	// if err != nil {
	// 	log.Print(err)
	// 	return
	// }
	// http.Redirect(w, r, u, http.StatusSeeOther)
}
