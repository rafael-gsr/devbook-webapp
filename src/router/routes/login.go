package routes

import (
	"net/http"

	"webapp/src/controllers"
)

// loginRoutes is the routes associated with the login
var loginRoutes = []Route{
	{
		URI:       "/",
		method:    http.MethodGet,
		handler:   controllers.LoginController{}.GetLoginPage,
		needsAuth: false,
	},

	{
		URI:       "/login",
		method:    http.MethodGet,
		handler:   controllers.LoginController{}.GetLoginPage,
		needsAuth: false,
	},
}
