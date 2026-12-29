// Package favorites enregistre la liste commune des favoris dans un fichier JSON.
package favorites

import (
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"sync"

	"datadex/internal/tmdb"
)

var ErrNotFavorite = errors.New("ce film n'est pas dans les favoris")

// Store protège le fichier contre les écritures simultanées.
type Store struct {
	path string
	mu   sync.Mutex
}

func NewStore(path string) *Store {
	return &Store{path: path}
}

// List renvoie les favoris. Un fichier absent ou vide donne une liste vide.
func (s *Store) List() ([]tmdb.Movie, error) {
	s.mu.Lock()
	defer s.mu.Unlock()
	return s.read()
}

// Add ajoute un film s'il n'est pas déjà présent.
func (s *Store) Add(movie tmdb.Movie) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	movies, err := s.read()
	if err != nil {
		return err
	}
	for _, m := range movies {
		if m.ID == movie.ID {
			return nil
		}
	}
	return s.write(append(movies, movie))
}

// Remove supprime un film de la liste.
func (s *Store) Remove(id int) error {
	s.mu.Lock()
	defer s.mu.Unlock()

	movies, err := s.read()
	if err != nil {
		return err
	}
	kept := slices.DeleteFunc(movies, func(m tmdb.Movie) bool { return m.ID == id })
	if len(kept) == len(movies) {
		return ErrNotFavorite
	}
	return s.write(kept)
}

func (s *Store) read() ([]tmdb.Movie, error) {
	data, err := os.ReadFile(s.path)
	if errors.Is(err, fs.ErrNotExist) || (err == nil && len(data) == 0) {
		return []tmdb.Movie{}, nil
	}
	if err != nil {
		return nil, fmt.Errorf("lecture des favoris : %w", err)
	}
	var movies []tmdb.Movie
	if err := json.Unmarshal(data, &movies); err != nil {
		return nil, fmt.Errorf("fichier des favoris corrompu : %w", err)
	}
	return movies, nil
}

// write passe par un fichier temporaire pour ne jamais laisser un fichier à moitié écrit.
func (s *Store) write(movies []tmdb.Movie) error {
	data, err := json.MarshalIndent(movies, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(s.path), 0o755); err != nil {
		return fmt.Errorf("écriture des favoris : %w", err)
	}
	tmp := s.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("écriture des favoris : %w", err)
	}
	return os.Rename(tmp, s.path)
}
