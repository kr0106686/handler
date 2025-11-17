package page

import (
	"net/http"
)

// var socketURL = os.Getenv("SOCKET_URL")

func (h *Handler) Omok(w http.ResponseWriter, r *http.Request) {
	data := map[string]interface{}{
		"title": "omok",
		// "socketURL": socketURL,
	}

	if err := h.ReadHtmlTmpl(w, "omok", data); err != nil {
		http.Error(w, err.Error(), 400)
	}
}
