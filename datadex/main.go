// DataDex Cinéma : serveur web qui exploite l'API TMDB.
package main

import (
	"log"
	"net/http"
	"os"
	"time"

	"datadex/internal/catalog"
	"datadex/internal/config"
	"datadex/internal/favorites"
	"datadex/internal/handlers"
	"datadex/internal/tmdb"
)

func main() {
	config.LoadEnvFile(".env")

	token, apiKey := os.Getenv("TMDB_TOKEN"), os.Getenv("TMDB_API_KEY")
	if token == "" && apiKey == "" {
		log.Println("ATTENTION : aucune clé TMDB. Copiez .env.example vers .env et renseignez-la.")
	}

	client := tmdb.NewClient(os.Getenv("TMDB_BASE_URL"), token, apiKey)
	app, err := handlers.New(client, catalog.New(client, 30*time.Minute), favorites.NewStore("data/favoris.json"))
	if err != nil {
		log.Fatalf("initialisation impossible : %v", err)
	}

	server := &http.Server{
		Addr:              "localhost:8080",
		Handler:           app.Routes(),
		ReadHeaderTimeout: 5 * time.Second,
	}
	log.Println("DataDex Cinéma disponible sur http://localhost:8080")
	log.Fatal(server.ListenAndServe())
}
