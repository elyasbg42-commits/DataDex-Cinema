// Package tmdb centralise tous les appels à l'API TMDB.
package tmdb

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

const defaultBaseURL = "https://api.themoviedb.org/3"

var (
	ErrNotFound     = errors.New("ressource introuvable")
	ErrUnauthorized = errors.New("clé TMDB absente ou refusée")
	ErrUnavailable  = errors.New("service TMDB indisponible")
)

// Client appelle l'API avec un jeton (Bearer) ou une clé API.
type Client struct {
	baseURL, token, apiKey string
	http                   *http.Client
}

func NewClient(baseURL, token, apiKey string) *Client {
	if baseURL == "" {
		baseURL = defaultBaseURL
	}
	return &Client{baseURL: baseURL, token: token, apiKey: apiKey, http: &http.Client{Timeout: 8 * time.Second}}
}

// get exécute une requête GET et décode la réponse JSON dans target.
func (c *Client) get(ctx context.Context, path string, params url.Values, target any) error {
	if c.token == "" && c.apiKey == "" {
		return ErrUnauthorized
	}
	if params == nil {
		params = url.Values{}
	}
	params.Set("language", "fr-FR")
	if c.token == "" {
		params.Set("api_key", c.apiKey)
	}

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, c.baseURL+path+"?"+params.Encode(), nil)
	if err != nil {
		return fmt.Errorf("%w : requête invalide pour %s", ErrUnavailable, path)
	}
	if c.token != "" {
		req.Header.Set("Authorization", "Bearer "+c.token)
	}
	req.Header.Set("Accept", "application/json")

	resp, err := c.http.Do(req)
	if err != nil {
		// L'erreur d'origine contient l'URL, donc la clé : on ne la recopie pas.
		return fmt.Errorf("%w : connexion impossible (%s)", ErrUnavailable, path)
	}
	defer resp.Body.Close()

	switch {
	case resp.StatusCode == http.StatusUnauthorized:
		return ErrUnauthorized
	case resp.StatusCode == http.StatusNotFound:
		return ErrNotFound
	case resp.StatusCode != http.StatusOK:
		return fmt.Errorf("%w : code %d sur %s", ErrUnavailable, resp.StatusCode, path)
	}
	if err := json.NewDecoder(resp.Body).Decode(target); err != nil {
		return fmt.Errorf("%w : JSON invalide sur %s", ErrUnavailable, path)
	}
	return nil
}

// List lit une page d'une liste : "popular", "top_rated" ou "now_playing".
func (c *Client) List(ctx context.Context, name string, page int) ([]Movie, error) {
	var body struct {
		Results []Movie `json:"results"`
	}
	params := url.Values{"page": {strconv.Itoa(page)}}
	if err := c.get(ctx, "/movie/"+name, params, &body); err != nil {
		return nil, err
	}
	if body.Results == nil {
		return nil, fmt.Errorf("%w : réponse sans résultats", ErrUnavailable)
	}
	return body.Results, nil
}

// Genres renvoie la liste officielle des genres.
func (c *Client) Genres(ctx context.Context) ([]Genre, error) {
	var body struct {
		Genres []Genre `json:"genres"`
	}
	if err := c.get(ctx, "/genre/movie/list", nil, &body); err != nil {
		return nil, err
	}
	return body.Genres, nil
}

// Detail renvoie la fiche d'un film avec sa distribution.
func (c *Client) Detail(ctx context.Context, id int) (Detail, error) {
	var detail Detail
	params := url.Values{"append_to_response": {"credits"}}
	if err := c.get(ctx, "/movie/"+strconv.Itoa(id), params, &detail); err != nil {
		return Detail{}, err
	}
	if detail.ID != id || detail.Title == "" {
		return Detail{}, fmt.Errorf("%w : fiche incomplète", ErrUnavailable)
	}
	// La fiche fournit "genres" et non "genre_ids".
	for _, g := range detail.Genres {
		detail.GenreIDs = append(detail.GenreIDs, g.ID)
	}
	return detail, nil
}
