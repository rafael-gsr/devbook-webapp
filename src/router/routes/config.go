// Package routes defines the routes of the application package routes
package routes

import (
	"net/http"

	"github.com/gorilla/mux"
)

// Route represents a single application route
type Route struct {
	URI       string
	handler   func(w http.ResponseWriter, r *http.Request)
	needsAuth bool
	method    string
}

// ConfigureLoginRoutes is the function that manipulate the router to add the login routes
func ConfigureLoginRoutes(router *mux.Router) {
	for _, route := range loginRoutes {
		router.HandleFunc(route.URI, route.handler).Methods(route.method)
	}

	assetsFileServer := http.FileServer(http.Dir("src/assets/"))

	router.PathPrefix("/assets/").Handler(http.StripPrefix("/assets/", assetsFileServer))
}
