package shortcuts

import (
	"bufio"
/* 	"log" */
	"os"
	"strings"
)

func LoadEnv() error {
	file, err := os.Open(".env")
	if CheckError(err, "Le .env n'existe pas") { return err }
	defer file.Close()

	scanner := bufio.NewScanner(file)
	for scanner.Scan() {
		content := strings.TrimSpace(scanner.Text())
		key, value, found := strings.Cut(content, "=")
		if !found {
			continue
		}
		err := os.Setenv(key, value)
	/* 	log.Println(key, value) */
		if CheckError(err, "Erreur: La clef d'API n'a pas pu être Set up.") { return err }
	}
	return nil
}