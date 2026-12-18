package services

import (
	"cartridge/src/api"
	"cartridge/src/models"
)

func ShowGames() (models.Games, error) {
	return api.ShowGames()
}

func ShowGameById(id int) (models.Game, error) {
	return api.ShowGameById(id)
}
