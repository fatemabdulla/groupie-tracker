package handlers

import (
	"html/template"

)

var tpl *template.Template

func SetTemplates(t *template.Template) {
	tpl = t
}

