// Package router is tha packages that manage the application routes
package router

import (
	"webapp/src/router/routes"

	"github.com/gorilla/mux"
)

// CreateRouter creates and configure the application routes
func CreateRouter() *mux.Router {
	router := mux.NewRouter()
	routes.ConfigureLoginRoutes(router)

	return router
}
