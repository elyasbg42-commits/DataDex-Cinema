package handlers

import (
	"log"
	"net/http"
	"strconv"

	"datadex/internal/tmdb"
)

func (a *App) home(w http.ResponseWriter, r *http.Request) {
	movies, err := a.client.List(r.Context(), "now_playing", 1)
	if err != nil {
		a.fail(w, err)
		return
	}
	a.render(w, http.StatusOK, "home", view{Title: "Accueil", Nav: "home", Data: movies[:min(10, len(movies))]})
}

type detailData struct {
	Film       tmdb.Detail
	Directors  []string
	Cast       []string
	IsFavorite bool
}

func (a *App) detail(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		a.renderError(w, http.StatusBadRequest, "Identifiant de film invalide.")
		return
	}
	film, err := a.client.Detail(r.Context(), id)
	if err != nil {
		a.fail(w, err)
		return
	}

	data := detailData{Film: film}
	for _, p := range film.Credits.Crew {
		if p.Job == "Director" {
			data.Directors = append(data.Directors, p.Name)
		}
	}
	for _, p := range film.Credits.Cast {
		if len(data.Cast) == 8 {
			break
		}
		name := p.Name
		if p.Character != "" {
			name += " (" + p.Character + ")"
		}
		data.Cast = append(data.Cast, name)
	}

	saved, err := a.favorites.List()
	if err != nil {
		log.Print(err) // la fiche reste consultable
	}
	for _, m := range saved {
		if m.ID == id {
			data.IsFavorite = true
		}
	}
	a.render(w, http.StatusOK, "detail", view{Title: film.Title, Nav: "films", Data: data})
}

func (a *App) about(w http.ResponseWriter, r *http.Request) {
	a.render(w, http.StatusOK, "about", view{Title: "À propos", Nav: "about"})
}
