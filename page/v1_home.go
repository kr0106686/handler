package page

import "net/http"

func (h *Handler) Home(w http.ResponseWriter, r *http.Request) {
	data := map[string]interface{}{
		"title": "home",
	}

	if err := h.ReadHtmlTmpl(w, "home", data); err != nil {
		http.Error(w, err.Error(), 400)
	}
}
