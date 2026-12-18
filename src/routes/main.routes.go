package routes

import (
	"cartridge/src/controllers"
	"net/http"
)

func MainRouter() *http.ServeMux {
	router := http.NewServeMux()

	fs := http.FileServer(http.Dir("assets"))
	router.Handle("GET /static/", http.StripPrefix("/static/", fs))

	router.HandleFunc("GET /{$}", controllers.ShowGames)
	router.HandleFunc("GET /games/{id}", controllers.ShowGameById)

	return router
}


