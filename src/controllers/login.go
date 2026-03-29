package controllers

import (
	"net/http"

	"webapp/src/utils"
)

type LoginController struct{}

// GetLoginPage returns the login page
func (controller LoginController) GetLoginPage(w http.ResponseWriter, r *http.Request) {
	utils.WriteTemplate(w, "login.html", nil)
}
