package controllers

import (
	"net/http"
)

type LoginController struct{}

func (controller LoginController) Get(w http.ResponseWriter, r *http.Request) {
	w.Write([]byte("hwllo"))
}
