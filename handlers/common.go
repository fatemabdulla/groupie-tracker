package handlers

import (
	"html/template"
	"main/models"
)

var tpl *template.Template
var ApiData *models.APIdata
func SetTemplates(t *template.Template) {
	tpl = t
}

func SetApiData(d *models.APIdata){
	ApiData =d
}