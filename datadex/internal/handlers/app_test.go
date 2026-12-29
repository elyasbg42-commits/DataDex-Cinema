package handlers

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/http/httptest"
	"net/url"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"

	"datadex/internal/catalog"
	"datadex/internal/favorites"
	"datadex/internal/tmdb"
)

// fakeTMDB imite les endpoints utilisés, sans accès internet.
func fakeTMDB() *httptest.Server {
	return httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		path := r.URL.Path
		switch {
		case path == "/genre/movie/list":
			fmt.Fprint(w, `{"genres":[{"id":18,"name":"Drame"},{"id":35,"name":"Comédie"}]}`)
		case path == "/movie/popular" || path == "/movie/top_rated" || path == "/movie/now_playing":
			page, _ := strconv.Atoi(r.URL.Query().Get("page"))
			list := []tmdb.Movie{}
			for i := 1; i <= 20; i++ {
				id := (page-1)*20 + i
				list = append(list, tmdb.Movie{ID: id, Title: fmt.Sprintf("Été %d", id), ReleaseDate: fmt.Sprintf("%d-01-01", 2000+id%20), VoteAverage: float64(id % 10), GenreIDs: []int{[]int{18, 35}[id%2]}})
			}
			json.NewEncoder(w).Encode(map[string]any{"results": list})
		case path == "/movie/999":
			w.WriteHeader(http.StatusNotFound)
		case path == "/movie/500":
			fmt.Fprint(w, `pas du JSON`)
		default:
			id, _ := strconv.Atoi(strings.TrimPrefix(path, "/movie/"))
			fmt.Fprintf(w, `{"id":%d,"title":"Film %d","runtime":100,"genres":[{"id":18,"name":"Drame"}],"credits":{"cast":[],"crew":[{"name":"A","job":"Director"}]}}`, id, id)
		}
	}))
}

func newSite(t *testing.T, apiURL string) *httptest.Server {
	t.Helper()
	client := tmdb.NewClient(apiURL, "jeton", "")
	app, err := New(client, catalog.New(client, time.Hour), favorites.NewStore(filepath.Join(t.TempDir(), "favoris.json")))
	if err != nil {
		t.Fatal(err)
	}
	site := httptest.NewServer(app.Routes())
	t.Cleanup(site.Close)
	return site
}

func check(t *testing.T, resp *http.Response, err error, status int, contains string) {
	t.Helper()
	if err != nil {
		t.Fatal(err)
	}
	defer resp.Body.Close()
	body, _ := io.ReadAll(resp.Body)
	if resp.StatusCode != status || !strings.Contains(string(body), contains) {
		t.Errorf("%s : code %d (attendu %d), texte %q attendu", resp.Request.URL, resp.StatusCode, status, contains)
	}
}

func TestPages(t *testing.T) {
	api := fakeTMDB()
	defer api.Close()
	site := newSite(t, api.URL)

	cases := []struct {
		path   string
		status int
		text   string
	}{
		{"/", 200, "En salle"},
		{"/films", 200, "Page 1 sur 10"},
		{"/films?par_page=30&page=999", 200, "Page 7 sur 7"},
		{"/films?genre=18&annee_min=2004&annee_max=2004&note=4", 200, "10 film(s)"},
		{"/recherche?q=ete+200", 200, "1 film(s)"},
		{"/recherche?q=zzzz", 200, "Aucun résultat"},
		{"/films/5", 200, "Ajouter aux favoris"},
		{"/favoris", 200, "Aucun favori"},
		{"/a-propos", 200, "FAQ"},
		{"/static/style.css", 200, ".grid"},
		{"/static/", 404, "n&#39;existe pas"},
		{"/films/abc", 400, "invalide"},
		{"/films?page=-1", 400, "invalide"},
		{"/films?par_page=17", 400, "invalide"},
		{"/films?annee_min=2020&annee_max=2000", 400, "invalide"},
		{"/films/999", 404, "introuvable"},
		{"/films/500", 502, "indisponible"},
		{"/nimporte", 404, "Erreur 404"},
	}
	for _, c := range cases {
		resp, err := http.Get(site.URL + c.path)
		check(t, resp, err, c.status, c.text)
	}
}

func TestFavorites(t *testing.T) {
	api := fakeTMDB()
	defer api.Close()
	site := newSite(t, api.URL)

	resp, err := http.PostForm(site.URL+"/favoris", url.Values{"id": {"5"}})
	check(t, resp, err, 200, "Film 5")
	resp, err = http.Get(site.URL + "/films/5")
	check(t, resp, err, 200, "Retirer des favoris")
	resp, err = http.PostForm(site.URL+"/favoris/5/supprimer", nil)
	check(t, resp, err, 200, "Aucun favori")
	resp, err = http.PostForm(site.URL+"/favoris/5/supprimer", nil)
	check(t, resp, err, 404, "pas dans vos favoris")
}

func TestAPIOffline(t *testing.T) {
	api := fakeTMDB()
	api.Close()
	site := newSite(t, api.URL)

	for _, path := range []string{"/", "/films", "/films/1"} {
		resp, err := http.Get(site.URL + path)
		check(t, resp, err, 502, "indisponible")
	}
}
