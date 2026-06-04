// Package utils contais the application utilities
package utils

import (
	"fmt"
	"net/http"
	"text/template"
)

// templates is the var that contains all the templates created inside /views
var templates *template.Template

func ConfigureTemplates() {
	templates = template.Must(template.ParseGlob("src/views/*.html"))
}

func WriteTemplate(w http.ResponseWriter, templateName string, data any) {
	error := templates.ExecuteTemplate(w, templateName, data)

	if error != nil {
		fmt.Println(error)
	}
}
