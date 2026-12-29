// Package catalog construit la collection de films et la manipule en Go.
package catalog

import (
	"context"
	"log"
	"sync"
	"time"

	"datadex/internal/tmdb"
)

// Nombre de lots de 20 films chargés par liste.
const batches = 10

// Catalog garde la collection en mémoire pour limiter les appels à l'API.
type Catalog struct {
	client *tmdb.Client
	ttl    time.Duration

	mu       sync.Mutex
	movies   []tmdb.Movie
	genres   []tmdb.Genre
	loadedAt time.Time
}

func New(client *tmdb.Client, ttl time.Duration) *Catalog {
	return &Catalog{client: client, ttl: ttl}
}

// All renvoie la collection et les genres. Si le rafraîchissement échoue,
// les anciennes données sont conservées.
func (c *Catalog) All(ctx context.Context) ([]tmdb.Movie, []tmdb.Genre, error) {
	c.mu.Lock()
	defer c.mu.Unlock()

	if c.movies != nil && time.Since(c.loadedAt) < c.ttl {
		return c.movies, c.genres, nil
	}
	// Le chargement ne doit pas être annulé si le premier visiteur part.
	movies, genres, err := c.load(context.WithoutCancel(ctx))
	if err != nil {
		if c.movies != nil {
			log.Printf("rafraîchissement impossible, ancien cache utilisé : %v", err)
			return c.movies, c.genres, nil
		}
		return nil, nil, err
	}
	c.movies, c.genres, c.loadedAt = movies, genres, time.Now()
	return movies, genres, nil
}

// load télécharge les listes "popular" et "top_rated" puis retire les doublons.
func (c *Catalog) load(ctx context.Context) ([]tmdb.Movie, []tmdb.Genre, error) {
	genres, err := c.client.Genres(ctx)
	if err != nil {
		return nil, nil, err
	}

	lists := []string{"popular", "top_rated"}
	results := make([][]tmdb.Movie, len(lists)*batches)
	errs := make([]error, len(results))
	limit := make(chan struct{}, 5) // 5 requêtes simultanées au maximum
	var wg sync.WaitGroup

	for i := range results {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			limit <- struct{}{}
			defer func() { <-limit }()
			results[i], errs[i] = c.client.List(ctx, lists[i/batches], i%batches+1)
		}(i)
	}
	wg.Wait()

	seen := map[int]bool{}
	movies := []tmdb.Movie{}
	for i, batch := range results {
		if errs[i] != nil {
			return nil, nil, errs[i]
		}
		for _, m := range batch {
			if m.ID > 0 && m.Title != "" && !seen[m.ID] {
				seen[m.ID] = true
				movies = append(movies, m)
			}
		}
	}
	return movies, genres, nil
}
