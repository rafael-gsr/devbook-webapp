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
		handler:   controllers.LoginController{}.Get,
		needsAuth: false,
	},
}
