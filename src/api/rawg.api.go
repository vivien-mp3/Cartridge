package api

import (
	"cartridge/src/models"
	"cartridge/src/shortcuts"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"os"
	"time"
)

const (
	URL = "https://api.rawg.io/api"
)
var (
	KEY = getAPIkey()
)

var client = http.Client{
	Timeout: 5 * time.Second,
}

func getAPIkey() string {
	err := shortcuts.LoadEnv()
	if shortcuts.CheckError(err, "La clef d'API ne peut pas être utilisé.") { return "" }
	return os.Getenv("APIKEY")
}

func get(URL, endpoint string, dest any) error {
	request, requestErr := http.NewRequest(http.MethodGet, URL + endpoint, nil)

	if shortcuts.CheckError(requestErr, "Une erreur s'est passé durant la requête.") { return requestErr }


	response, responseErr := client.Do(request)
	if shortcuts.CheckError(responseErr, "Une erreur s'est passé durant la réponse.") { return responseErr }

	defer response.Body.Close()

	err := json.NewDecoder(response.Body).Decode(dest)
	if shortcuts.CheckError(err, "Une erreur s'est avec le json.") { return err }
	
	return nil
}

func ShowGames() (models.Games, error) {
	var games models.Games
	err := get(URL, fmt.Sprintf("/games?key=%s&page_size=3", KEY), &games)
	if shortcuts.CheckError(err, "Une erreur s'est produite, le model n'a pas pu être copié") { return games, err }
	
	log.Println(games.Results[0].BackgroundImage) 

	return games, nil
}

func ShowGameById(id int) (models.Game, error) {
	var game models.Game
	err := get(URL, fmt.Sprintf("/games/%d?key=%s", id, KEY), &game)
	if shortcuts.CheckError(err, "Une erreur s'est produite, le model n'a pas pu être copié") { return game, err }
	

	return game, nil
}