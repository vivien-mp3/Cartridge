package controllers

import (
	"cartridge/src/services"
	"cartridge/src/shortcuts"
	"cartridge/src/templates"
	"net/http"
	"strconv"
)

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	templates.Render(w, http.StatusOK, "home", nil)
}


func ShowGames(w http.ResponseWriter, r *http.Request) {
	model, err := services.ShowGames()
	if shortcuts.CheckError(err, "Erreur avec euuuuh") { return }
	templates.Render(w, http.StatusOK, "home", model)
}

func ShowGameById(w http.ResponseWriter, r *http.Request) {
	id, idErr := strconv.Atoi(r.PathValue("id"))
	if shortcuts.CheckError(idErr, "Erreur avec l'id") { return }
	model, err := services.ShowGameById(id)
	if shortcuts.CheckError(err, "Erreur avec euuuuh") { return }
	templates.Render(w, http.StatusOK, "gameShowcase", model)
}
