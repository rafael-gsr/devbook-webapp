package controllers

import (
	"net/http"
)

type LoginController struct{}

// GetLoginPage returns the login page
func (controller LoginController) GetLoginPage(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("hwllo"))
}
