package page

import (
	"fmt"
	"net/http"
	"path"
	"text/template"
)

const (
	pagePath   = "/templates/page"
	layoutPath = "/templates/layout/*.html"
)

type Handler struct {
}

func (f *Handler) ReadHtmlTmpl(w http.ResponseWriter, name string, data map[string]interface{}) error {

	fileName := fmt.Sprintf("%s.html", name)
	filePath := path.Join(pagePath, fileName)

	return template.Must(f.readLayoutTmpl().ParseFiles(filePath)).Execute(w, data)
}

func (f *Handler) readLayoutTmpl() *template.Template {
	return template.Must(template.ParseGlob(layoutPath))
}

func NewPageHandler() *Handler {
	return &Handler{}
}
