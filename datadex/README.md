# DataDex Cinéma

## Présentation

Projet DataDex « fetch & show » (Ynov) sur le thème du cinéma. Le site récupère des films depuis l'API TMDB et propose :

- une recherche sur le titre, le titre original et le synopsis ;
- des filtres cumulables : genre, année (minimum et maximum), note minimale ;
- une pagination à 10, 20 ou 30 films par page ;
- des favoris communs à tous les visiteurs, enregistrés dans `data/favoris.json`.

Tout est traité côté serveur en Go, avec la seule bibliothèque standard et sans JavaScript.

## Prérequis

- Go 1.22 ou plus récent (https://go.dev/dl/)
- un compte TMDB gratuit et sa clé API (https://www.themoviedb.org/settings/api)
- une connexion internet

## Installation et lancement

1. Ouvrir un terminal dans le dossier du projet.
2. Copier `.env.example` en `.env` (Windows : `copy .env.example .env`, macOS/Linux : `cp .env.example .env`).
3. Coller dans `.env` le jeton après `TMDB_TOKEN=` ou la clé après `TMDB_API_KEY=`.
4. Lancer `go run .`
5. Ouvrir http://localhost:8080

Le premier affichage de la collection prend quelques secondes (chargement des films, gardés ensuite 30 minutes en mémoire).

Tests : `go test ./...`

## Routes

| Méthode | Route | Description |
|---|---|---|
| GET | `/` | Accueil et films en salle |
| GET | `/films` | Collection avec filtres et pagination |
| GET | `/films/{id}` | Détails d'un film |
| GET | `/recherche` | Résultats de recherche (filtres et pagination inclus) |
| GET | `/favoris` | Liste des favoris |
| POST | `/favoris` | Ajout d'un favori (champ `id`) |
| POST | `/favoris/{id}/supprimer` | Suppression d'un favori |
| GET | `/a-propos` | Présentation et FAQ |
| GET | `/static/...` | Feuille de style |

Paramètres de `/films` et `/recherche` : `q`, `genre`, `annee_min`, `annee_max`, `note`, `par_page`, `page`.

## API et endpoints

API : TMDB v3 (`https://api.themoviedb.org/3`), REST, JSON.

| Endpoint | Utilisation |
|---|---|
| `GET /movie/popular` | Collection |
| `GET /movie/top_rated` | Collection |
| `GET /movie/now_playing` | Accueil |
| `GET /genre/movie/list` | Noms des genres pour le filtre |
| `GET /movie/{id}?append_to_response=credits` | Détails, distribution, ajout aux favoris |

La collection est formée des 10 premiers lots de `popular` et de `top_rated`, sans doublons. Le paramètre `page` de TMDB sert uniquement à la télécharger : la pagination vue par l'utilisateur est faite en Go. La recherche porte sur cette collection, pas sur tout le catalogue TMDB.

## Gestion des erreurs

| Cas | Réponse |
|---|---|
| Valeur invalide dans l'URL | 400 |
| Route, film ou favori inexistant | 404 |
| TMDB hors ligne, réponse incorrecte ou clé refusée | 502 |
| Fichier des favoris illisible | 500 |

## Arborescence

```
main.go              démarrage du serveur
internal/config      lecture du .env
internal/tmdb        appels à l'API et structures
internal/catalog     collection, recherche, filtres, pagination
internal/favorites   persistance JSON
internal/handlers    routes et pages
web/templates        HTML
web/static           CSS
data                 fichier des favoris
```
