// Package handlers associe les routes aux pages.
package handlers

import (
	"bytes"
	"errors"
	"fmt"
	"html/template"
	"io/fs"
	"log"
	"net/http"
	"strings"

	"datadex/internal/catalog"
	"datadex/internal/favorites"
	"datadex/internal/tmdb"
	"datadex/web"
)

type App struct {
	client    *tmdb.Client
	catalog   *catalog.Catalog
	favorites *favorites.Store
	templates map[string]*template.Template
}

// view est la structure reçue par tous les templates.
type view struct {
	Title, Nav, Query string
	Data              any
}

func New(client *tmdb.Client, cat *catalog.Catalog, store *favorites.Store) (*App, error) {
	funcs := template.FuncMap{
		"poster": func(path string) string {
			if path == "" {
				return ""
			}
			return "https://image.tmdb.org/t/p/w342" + path
		},
		"note": func(v float64) string { return fmt.Sprintf("%.1f", v) },
		"add":  func(a, b int) int { return a + b },
	}

	app := &App{client: client, catalog: cat, favorites: store, templates: map[string]*template.Template{}}
	for _, name := range []string{"home", "collection", "detail", "favorites", "about", "error"} {
		t, err := template.New("layout.html").Funcs(funcs).ParseFS(web.Files,
			"templates/layout.html", "templates/partials.html", "templates/"+name+".html")
		if err != nil {
			return nil, err
		}
		app.templates[name] = t
	}
	return app, nil
}

// Routes déclare toutes les URL du site.
func (a *App) Routes() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /{$}", a.home)
	mux.HandleFunc("GET /films", a.collection)
	mux.HandleFunc("GET /films/{id}", a.detail)
	mux.HandleFunc("GET /recherche", a.search)
	mux.HandleFunc("GET /favoris", a.listFavorites)
	mux.HandleFunc("POST /favoris", a.addFavorite)
	mux.HandleFunc("POST /favoris/{id}/supprimer", a.removeFavorite)
	mux.HandleFunc("GET /a-propos", a.about)

	static, _ := fs.Sub(web.Files, "static")
	files := http.StripPrefix("/static/", http.FileServerFS(static))
	mux.HandleFunc("GET /static/", func(w http.ResponseWriter, r *http.Request) {
		if strings.HasSuffix(r.URL.Path, "/") {
			a.renderError(w, http.StatusNotFound, "Cette page n'existe pas.")
			return
		}
		files.ServeHTTP(w, r)
	})

	mux.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		a.renderError(w, http.StatusNotFound, "Cette page n'existe pas.")
	})
	return a.recoverPanic(sameOrigin(mux))
}

// sameOrigin refuse les formulaires envoyés depuis un autre site.
func sameOrigin(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		origin := r.Header.Get("Origin")
		if r.Method == http.MethodPost && origin != "" && origin != "http://"+r.Host {
			http.Error(w, "Requête refusée.", http.StatusForbidden)
			return
		}
		next.ServeHTTP(w, r)
	})
}

// recoverPanic évite qu'une erreur imprévue coupe la réponse.
func (a *App) recoverPanic(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				log.Printf("panic sur %s : %v", r.URL.Path, err)
				a.renderError(w, http.StatusInternalServerError, "Une erreur interne est survenue.")
			}
		}()
		next.ServeHTTP(w, r)
	})
}

// render génère la page en mémoire avant de l'envoyer : pas de page à moitié affichée.
func (a *App) render(w http.ResponseWriter, status int, name string, v view) {
	var buf bytes.Buffer
	if err := a.templates[name].Execute(&buf, v); err != nil {
		log.Printf("template %s : %v", name, err)
		http.Error(w, "Erreur interne", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.WriteHeader(status)
	w.Write(buf.Bytes())
}

func (a *App) renderError(w http.ResponseWriter, status int, message string) {
	a.render(w, status, "error", view{Title: "Erreur", Data: struct {
		Code    int
		Message string
	}{status, message}})
}

// fail traduit une erreur technique en page compréhensible.
func (a *App) fail(w http.ResponseWriter, err error) {
	log.Print(err)
	switch {
	case errors.Is(err, tmdb.ErrNotFound):
		a.renderError(w, http.StatusNotFound, "Ce film est introuvable.")
	case errors.Is(err, favorites.ErrNotFavorite):
		a.renderError(w, http.StatusNotFound, "Ce film n'est pas dans vos favoris.")
	case errors.Is(err, tmdb.ErrUnauthorized):
		a.renderError(w, http.StatusBadGateway, "La clé TMDB est absente ou refusée. Vérifiez le fichier .env puis relancez le serveur.")
	case errors.Is(err, tmdb.ErrUnavailable):
		a.renderError(w, http.StatusBadGateway, "Le service TMDB est momentanément indisponible. Réessayez dans quelques instants.")
	default:
		a.renderError(w, http.StatusInternalServerError, "Une erreur interne est survenue.")
	}
}
