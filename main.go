package main

import (
	"log"
	"cartridge/src/templates"
	"cartridge/src/routes"
	"net/http"
)

func main() {
	templates.LoadTemplates()
	router := routes.MainRouter()

	log.Println("Serveur lancé sur http://localhost:8080")
	err := http.ListenAndServe(":8080", router)
	if err != nil {
		log.Fatalf("Une erreur est parvenue au lancement du serveur: %v", err)
	}
}
