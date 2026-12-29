package catalog

import (
	"slices"
	"strings"

	"datadex/internal/tmdb"
)

// Filters regroupe les filtres cumulables. La valeur 0 désactive un filtre.
type Filters struct {
	Genre     int
	YearMin   int
	YearMax   int
	MinRating float64
}

var accents = strings.NewReplacer(
	"à", "a", "â", "a", "ä", "a", "á", "a", "ç", "c",
	"é", "e", "è", "e", "ê", "e", "ë", "e", "î", "i", "ï", "i", "í", "i",
	"ô", "o", "ö", "o", "ó", "o", "ù", "u", "û", "u", "ü", "u", "ú", "u",
	"ñ", "n", "œ", "oe", "’", "'",
)

// normalize ignore la casse et les accents.
func normalize(s string) string {
	return accents.Replace(strings.ToLower(strings.TrimSpace(s)))
}

// Search cherche dans le titre, le titre original et le synopsis.
// Les correspondances sur les titres sont placées en premier.
func Search(movies []tmdb.Movie, query string) []tmdb.Movie {
	q := normalize(query)
	if q == "" {
		return movies
	}
	inTitle, inOverview := []tmdb.Movie{}, []tmdb.Movie{}
	for _, m := range movies {
		switch {
		case strings.Contains(normalize(m.Title), q), strings.Contains(normalize(m.OriginalTitle), q):
			inTitle = append(inTitle, m)
		case strings.Contains(normalize(m.Overview), q):
			inOverview = append(inOverview, m)
		}
	}
	return append(inTitle, inOverview...)
}

// Filter parcourt la collection et ne garde que les films qui passent tous les filtres.
func Filter(movies []tmdb.Movie, f Filters) []tmdb.Movie {
	kept := []tmdb.Movie{}
	for _, m := range movies {
		year := m.Year()
		if f.Genre != 0 && !slices.Contains(m.GenreIDs, f.Genre) {
			continue
		}
		if f.YearMin != 0 && year < f.YearMin {
			continue
		}
		if f.YearMax != 0 && (year == 0 || year > f.YearMax) {
			continue
		}
		if m.VoteAverage < f.MinRating {
			continue
		}
		kept = append(kept, m)
	}
	return kept
}

// Page décrit une page de résultats.
type Page struct {
	Items      []tmdb.Movie
	Number     int
	TotalPages int
	Total      int
}

// Paginate découpe la collection. Un numéro trop grand mène à la dernière page.
func Paginate(movies []tmdb.Movie, number, size int) Page {
	if size < 1 {
		size = 20
	}
	totalPages := max(1, (len(movies)+size-1)/size)
	number = min(max(1, number), totalPages)
	start := (number - 1) * size
	end := min(start+size, len(movies))
	return Page{Items: movies[start:end], Number: number, TotalPages: totalPages, Total: len(movies)}
}
