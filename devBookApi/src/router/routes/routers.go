package routes

import (
	"net/http"

	"github.com/gorilla/mux"
)

// Route representa as rotas da API
type Route struct {
	URI                   string
	Method                string
	Function              func(w http.ResponseWriter, r *http.Request)
	RequireAuthentication bool
}

func Configure(router *mux.Router) *mux.Router {
	for _, route := range usersRoutes {
		router.HandleFunc(route.URI, route.Function).Methods(route.Method)
	}
	return router
}
