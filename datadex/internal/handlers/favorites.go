package handlers

import (
	"net/http"
	"strconv"
	"strings"
)

func (a *App) listFavorites(w http.ResponseWriter, r *http.Request) {
	movies, err := a.favorites.List()
	if err != nil {
		a.fail(w, err)
		return
	}
	a.render(w, http.StatusOK, "favorites", view{Title: "Mes favoris", Nav: "favorites", Data: movies})
}

func (a *App) addFavorite(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.FormValue("id"))
	if err != nil || id < 1 {
		a.renderError(w, http.StatusBadRequest, "Identifiant de film invalide.")
		return
	}
	// On vérifie auprès de l'API que le film existe avant de l'enregistrer.
	film, err := a.client.Detail(r.Context(), id)
	if err != nil {
		a.fail(w, err)
		return
	}
	if err := a.favorites.Add(film.Movie); err != nil {
		a.fail(w, err)
		return
	}
	redirectBack(w, r)
}

func (a *App) removeFavorite(w http.ResponseWriter, r *http.Request) {
	id, err := strconv.Atoi(r.PathValue("id"))
	if err != nil || id < 1 {
		a.renderError(w, http.StatusBadRequest, "Identifiant de film invalide.")
		return
	}
	if err := a.favorites.Remove(id); err != nil {
		a.fail(w, err)
		return
	}
	redirectBack(w, r)
}

// redirectBack n'accepte qu'un chemin interne au site.
func redirectBack(w http.ResponseWriter, r *http.Request) {
	target := r.FormValue("retour")
	if !strings.HasPrefix(target, "/") || strings.HasPrefix(target, "//") || strings.Contains(target, "\\") {
		target = "/favoris"
	}
	http.Redirect(w, r, target, http.StatusSeeOther)
}
