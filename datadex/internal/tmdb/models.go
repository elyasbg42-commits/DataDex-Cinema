package tmdb

import "strconv"

// Movie est un film tel que renvoyé par les listes de TMDB.
// Les mêmes champs sont enregistrés dans le fichier des favoris.
type Movie struct {
	ID               int     `json:"id"`
	Title            string  `json:"title"`
	OriginalTitle    string  `json:"original_title"`
	Overview         string  `json:"overview"`
	PosterPath       string  `json:"poster_path"`
	ReleaseDate      string  `json:"release_date"`
	VoteAverage      float64 `json:"vote_average"`
	OriginalLanguage string  `json:"original_language"`
	GenreIDs         []int   `json:"genre_ids"`
}

// Year renvoie l'année de sortie, ou 0 si elle est inconnue.
func (m Movie) Year() int {
	if len(m.ReleaseDate) < 4 {
		return 0
	}
	year, err := strconv.Atoi(m.ReleaseDate[:4])
	if err != nil {
		return 0
	}
	return year
}

// Genre associe un identifiant à un nom.
type Genre struct {
	ID   int    `json:"id"`
	Name string `json:"name"`
}

// Detail est la fiche complète d'un film.
type Detail struct {
	Movie
	Genres       []Genre `json:"genres"`
	Runtime      int     `json:"runtime"`
	Tagline      string  `json:"tagline"`
	BackdropPath string  `json:"backdrop_path"`
	Credits      struct {
		Cast []struct {
			Name      string `json:"name"`
			Character string `json:"character"`
		} `json:"cast"`
		Crew []struct {
			Name string `json:"name"`
			Job  string `json:"job"`
		} `json:"crew"`
	} `json:"credits"`
}
