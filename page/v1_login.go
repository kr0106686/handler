package page

import "net/http"

func (h *Handler) Login(w http.ResponseWriter, r *http.Request) {
	data := map[string]interface{}{
		"title": "login",
	}

	if err := h.ReadHtmlTmpl(w, "login", data); err != nil {
		http.Error(w, err.Error(), 400)
	}
}
