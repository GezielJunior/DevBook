package router

import (
	"devBookApi/src/router/routes"

	"github.com/gorilla/mux"
)

// Generate vai retornar um router com as rotas configuradas
func Generate() *mux.Router {
	router := mux.NewRouter()
	return routes.Configure(router)
}
