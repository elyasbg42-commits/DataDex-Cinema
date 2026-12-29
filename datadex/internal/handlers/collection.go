package handlers

import (
	"errors"
	"net/http"
	"net/url"
	"slices"
	"strconv"
	"strings"

	"datadex/internal/catalog"
	"datadex/internal/tmdb"
)

var pageSizes = []int{10, 20, 30}

var errInvalidValue = errors.New("valeur invalide")

type params struct {
	Query   string
	Filters catalog.Filters
	Page    int
	PerPage int
}

// parseParams lit et contrôle les valeurs de l'URL.
func parseParams(q url.Values) (params, error) {
	p := params{Query: strings.TrimSpace(q.Get("q")), Page: 1, PerPage: 20}
	if len(p.Query) > 100 {
		return p, errInvalidValue
	}

	// readInt laisse la valeur par défaut si le champ est vide.
	var failed bool
	readInt := func(name string, target *int, low, high int) {
		raw := q.Get(name)
		if raw == "" {
			return
		}
		n, err := strconv.Atoi(raw)
		if err != nil || n < low || n > high {
			failed = true
			return
		}
		*target = n
	}

	rating := 0
	readInt("genre", &p.Filters.Genre, 1, 1_000_000)
	readInt("annee_min", &p.Filters.YearMin, 1880, 2100)
	readInt("annee_max", &p.Filters.YearMax, 1880, 2100)
	readInt("note", &rating, 0, 9)
	readInt("page", &p.Page, 1, 1_000_000)
	readInt("par_page", &p.PerPage, 1, 100)
	p.Filters.MinRating = float64(rating)

	f := p.Filters
	if failed || !slices.Contains(pageSizes, p.PerPage) || (f.YearMin != 0 && f.YearMax != 0 && f.YearMin > f.YearMax) {
		return p, errInvalidValue
	}
	return p, nil
}

type collectionData struct {
	Action, Heading string
	Params          params
	Genres          []tmdb.Genre
	Sizes, Ratings  []int
	Result          catalog.Page
	PrevURL         string
	NextURL         string
}

func (a *App) collection(w http.ResponseWriter, r *http.Request) {
	a.list(w, r, "/films", "Tous les films", "films")
}

func (a *App) search(w http.ResponseWriter, r *http.Request) {
	a.list(w, r, "/recherche", "Recherche", "search")
}

// list enchaîne recherche, filtres puis pagination.
func (a *App) list(w http.ResponseWriter, r *http.Request, action, heading, nav string) {
	p, err := parseParams(r.URL.Query())
	if err != nil {
		a.renderError(w, http.StatusBadRequest, "Un des critères est invalide. Vérifiez les années (entre 1880 et 2100, minimum avant maximum) et la page demandée.")
		return
	}
	movies, genres, err := a.catalog.All(r.Context())
	if err != nil {
		a.fail(w, err)
		return
	}

	found := catalog.Filter(catalog.Search(movies, p.Query), p.Filters)
	result := catalog.Paginate(found, p.Page, p.PerPage)

	// pageURL conserve la recherche et les filtres quand on change de page.
	pageURL := func(n int) string {
		q := r.URL.Query()
		q.Set("page", strconv.Itoa(n))
		return action + "?" + q.Encode()
	}
	data := collectionData{
		Action: action, Heading: heading, Params: p, Genres: genres,
		Sizes: pageSizes, Ratings: []int{5, 6, 7, 8}, Result: result,
	}
	if result.Number > 1 {
		data.PrevURL = pageURL(result.Number - 1)
	}
	if result.Number < result.TotalPages {
		data.NextURL = pageURL(result.Number + 1)
	}
	a.render(w, http.StatusOK, "collection", view{Title: heading, Nav: nav, Query: p.Query, Data: data})
}
