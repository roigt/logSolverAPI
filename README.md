# LogSolver

LogSolver est une API Go qui aide a analyser des logs applicatifs, identifier une cause probable et proposer une correction. Le projet combine une API HTTP avec Gin, une base SQLite pour les utilisateurs, Redis pour le cache et le rate limiting, et Gemini pour le fallback d'analyse IA.

Le coeur du projet aujourd'hui est une API REST securisee par JWT. Le depot contient aussi des briques historiques autour d'un watcher de fichier de log, mais elles ne sont pas branchees dans le binaire principal.

## Sommaire

- [Apercu](#apercu)
- [Fonctionnalites](#fonctionnalites)
- [Architecture](#architecture)
- [Structure du projet](#structure-du-projet)
- [Prerequis](#prerequis)
- [Configuration](#configuration)
- [Installation et lancement](#installation-et-lancement)
- [Deploiement Docker](#deploiement-docker)
- [API HTTP](#api-http)
- [Logique d'analyse](#logique-danalyse)
- [Persistance et cache](#persistance-et-cache)
- [Securite et limitations de debit](#securite-et-limitations-de-debit)
- [Tests](#tests)
- [Limitations actuelles](#limitations-actuelles)
- [Pistes d'amelioration](#pistes-damelioration)

## Apercu

LogSolver repond a trois besoins principaux :

1. creer un utilisateur et le stocker en SQLite ;
2. authentifier cet utilisateur et emettre un JWT ;
3. analyser une ligne de log protegee par authentification.

L'analyse suit une logique simple :

- si le log ne ressemble pas a une erreur, l'API renvoie une reponse vide ;
- si le log contient un motif connu comme `connection refused`, une reponse offline est renvoyee ;
- si le log a deja ete vu, Redis sert le resultat en cache ;
- sinon, le projet interroge Gemini, puis met le resultat en cache.

## Fonctionnalites

- API REST exposee par Gin.
- Creation de compte utilisateur avec hashage `bcrypt`.
- Authentification JWT en `HS256`.
- Analyse de logs via `POST /analyze`.
- Detection des doublons avec cache Redis.
- Cache des solutions pendant 5 minutes.
- Rate limiting sur les routes publiques et protegees.
- Execution via Docker Compose avec Redis integre.
- Tests unitaires et tests d'integration HTTP.
- Base SQLite creee automatiquement au demarrage si absente.

## Architecture

Flux principal du serveur :

```text
Client HTTP
   |
   v
Gin Router
   |
   +--> /register --> SQLite
   +--> /login    --> SQLite --> JWT
   |
   +--> /analyze  --> JWT middleware
                    --> rate limit middleware
                    --> analyseur
                          |
                          +--> regles offline
                          +--> Redis (doublons + solutions)
                          +--> Gemini (fallback)
```

Cycle de demarrage :

1. chargement des variables d'environnement via `godotenv.Load()`;
2. ouverture de la base SQLite `logServer.db`;
3. connexion a Redis sur l'adresse configuree, par defaut `localhost:6379`;
4. purge complete du cache Redis au boot ;
5. lancement d'une goroutine de nettoyage des limiteurs en memoire ;
6. exposition de l'API sur le port configure, par defaut `:8002`.

## Structure du projet

```text
.
|-- cmd/
|   |-- main.go                # point d'entree
|   |-- router.go              # declaration des routes
|   `-- api_integration_test.go
|-- internal/
|   |-- handler/               # handlers HTTP
|   |-- middleware/            # JWT + rate limiting
|   |-- models/                # DTO et structures de reponse
|   |-- repository/            # SQLite + Redis
|   |-- service/               # logique d'analyse
|   |-- watcher.go             # lecture de fichier de log (non branchee au main)
|   `-- ...
|-- tests/
|   `-- watcher_test.go        # benchmark sur le watcher
|-- go.mod
`-- README.md
```

## Prerequis

- Go `1.25.0` ou compatible avec le `go.mod`.
- Redis accessible sur l'adresse que vous configurez, `localhost:6379` par defaut.
- Une cle Gemini valide pour les appels IA.
- Un toolchain C/C++ compatible CGO pour `github.com/mattn/go-sqlite3`.

Sous Windows, si `go-sqlite3` ne compile pas, verifiez que MinGW, GCC ou un environnement compatible CGO est correctement installe.

## Configuration

Le projet lit un fichier `.env` via `godotenv.Load()`.

Variables attendues :

```env
GEMINI_API_KEY=your_gemini_api_key
JWT_APP_KEY=your_jwt_secret
APP_PORT=8002
SQLITE_DSN=logServer.db
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=
REDIS_DB=0
REDIS_PROTOCOL=2
```

Points importants :

- `JWT_APP_KEY` est obligatoire pour signer et verifier les JWT.
- `GEMINI_API_KEY` est necessaire pour le fallback IA.
- `APP_PORT` accepte `8002` ou `:8002`.
- `SQLITE_DSN` permet de choisir le chemin du fichier SQLite.
- `REDIS_ADDR`, `REDIS_PASSWORD`, `REDIS_DB` et `REDIS_PROTOCOL` pilotent la connexion Redis.
- Le fichier `.env` est charge depuis le repertoire de travail courant.
- Le depot contient un `cmd/.env`, donc la facon la plus simple de lancer le projet est de se placer dans `cmd/` puis de faire `go run .`.
- Un fichier [`.env.example`](./.env.example) est fourni pour le deploiement Docker Compose.

Si vous lancez le serveur depuis la racine avec `go run ./cmd`, le `.env` devra etre present a la racine du projet.

## Installation et lancement

### 1. Recuperer les dependances

```bash
git clone <url-du-repo>
cd LogSolver
go mod download
```

### 2. Demarrer Redis

Exemple local :

```bash
redis-server
```

### 3. Configurer les variables d'environnement

Creer un fichier `.env` dans le repertoire depuis lequel vous lancerez le binaire.

Exemple dans `cmd/.env` :

```env
GEMINI_API_KEY=your_gemini_api_key
JWT_APP_KEY=change_me_in_production
APP_PORT=8002
SQLITE_DSN=logServer.db
REDIS_ADDR=localhost:6379
REDIS_PASSWORD=
REDIS_DB=0
REDIS_PROTOCOL=2
```

### 4. Lancer l'API

Commande recommandee :

```bash
cd cmd
go run .
```

Le serveur ecoute alors par defaut sur :

```text
http://localhost:8002
```

Exemple de surcharge de configuration :

```bash
APP_PORT=9000 SQLITE_DSN=./data/logsolver.sqlite REDIS_ADDR=redis:6379 go run .
```

Artefacts generes au runtime :

- le fichier SQLite configure, `logServer.db` par defaut dans le repertoire courant ;
- des cles Redis de cache et de rate limiting ;
- un nettoyage du cache Redis au demarrage.

## Deploiement Docker

Le depot contient maintenant :

- un [`Dockerfile`](./Dockerfile) multi-stage pour builder et lancer l'API ;
- un [`docker-compose.yml`](./docker-compose.yml) avec l'application et Redis ;
- un [`.dockerignore`](./.dockerignore) pour eviter d'embarquer les fichiers locaux inutiles ;
- un [`.env.example`](./.env.example) pour les variables de deploiement.

### Lancement rapide

1. copier `.env.example` vers `.env` ;
2. renseigner au minimum `JWT_APP_KEY` et `GEMINI_API_KEY` ;
3. lancer la stack.

Commande :

```bash
docker compose up --build -d
```

L'API sera exposee par defaut sur :

```text
http://localhost:8002
```

### Commandes Docker utiles

Valider la configuration Compose :

```bash
docker compose config
```

Builder uniquement l'image applicative :

```bash
docker compose build app
```

Demarrer la stack en arriere-plan :

```bash
docker compose up --build -d
```

Voir l'etat des conteneurs :

```bash
docker compose ps
```

Suivre les logs de l'application :

```bash
docker compose logs -f app
```

Arreter la stack :

```bash
docker compose down
```

### Variables utilisees par Docker Compose

```env
GEMINI_API_KEY=yourGeminiKey
JWT_APP_KEY=change-me-in-production
APP_PORT=8002
SQLITE_DSN=/app/data/logServer.db
REDIS_ADDR=redis:6379
REDIS_PASSWORD=
REDIS_DB=0
REDIS_PROTOCOL=2
```

### Persistance

Docker Compose cree deux volumes nommes :

- `logsolver-data` pour la base SQLite ;
- `redis-data` pour Redis.

### Sequence de verification Docker

La sequence suivante permet de verifier rapidement que le deploiement est operationnel :

1. valider la configuration avec `docker compose config` ;
2. builder l'image avec `docker compose build app` ;
3. lancer la stack avec `docker compose up -d` ;
4. verifier les conteneurs avec `docker compose ps` ;
5. tester l'API sur `http://localhost:8002/register` ;
6. consulter les logs avec `docker compose logs -f app` ;
7. arreter avec `docker compose down`.

### Arret et suppression

```bash
docker compose down
```

Pour supprimer aussi les volumes persistants :

```bash
docker compose down -v
```

## API HTTP

### Resume des routes

| Methode | Route | Auth | Description |
| --- | --- | --- | --- |
| `GET` | `/health` | Non | Verifie que l'API, SQLite et Redis repondent |
| `GET` | `/metrics` | Non | Retourne les statistiques HTTP en memoire |
| `GET` | `/swagger` | Non | Affiche l'interface Swagger UI |
| `GET` | `/swagger/doc.json` | Non | Expose le document OpenAPI JSON |
| `POST` | `/register` | Non | Cree un utilisateur |
| `POST` | `/login` | Non | Retourne un JWT |
| `POST` | `/analyze` | Oui | Analyse une ligne de log |

### Endpoints systeme

Les endpoints suivants servent au monitoring, a la supervision et a la documentation de l'API :

- `/health` pour verifier que l'application et ses dependances critiques sont disponibles ;
- `/metrics` pour consulter les statistiques HTTP en memoire ;
- `/swagger` pour afficher l'interface de documentation interactive ;
- `/swagger/doc.json` pour recuperer la specification OpenAPI brute.

### `GET /health`

Endpoint public de sante applicative.

Il verifie :

- l'accessibilite de SQLite ;
- l'accessibilite de Redis.

Reponse de succes :

```json
{
  "status": "ok",
  "time": "2026-03-27T13:00:00Z",
  "checks": {
    "database": "up",
    "redis": "up"
  }
}
```

Si une dependance critique ne repond pas, l'endpoint retourne `503 Service Unavailable` avec un statut `degraded`.

Exemple :

```bash
curl http://localhost:8002/health
```

### `GET /metrics`

Endpoint public de statistiques HTTP en memoire.

Exemple de reponse :

```json
{
  "started_at": "2026-03-27T13:00:00Z",
  "uptime_seconds": 42,
  "total_requests": 12,
  "last_request_at": "2026-03-27T13:00:42Z",
  "goroutines": 10,
  "requests_by_route": {
    "GET /health": 2,
    "POST /login": 3
  },
  "requests_by_status": {
    "200": 10,
    "401": 2
  }
}
```

Exemple :

```bash
curl http://localhost:8002/metrics
```

### `GET /swagger`

Endpoint public de documentation interactive.

Il expose une interface Swagger UI qui permet :

- de consulter la documentation des routes ;
- de tester les endpoints directement depuis le navigateur.

L'interface charge son document OpenAPI depuis :

```text
/swagger/doc.json
```

Exemples :

```bash
curl http://localhost:8002/swagger
```

```bash
curl http://localhost:8002/swagger/doc.json
```

### `POST /register`

Route publique soumise au rate limit par IP.

Requete :

```json
{
  "name": "alice",
  "email": "alice@example.com",
  "password": "secret-password"
}
```

Reponse de succes :

```json
{
  "id": 1,
  "name": "alice",
  "email": "alice@example.com"
}
```

Erreurs possibles :

- `400 Bad Request` si le JSON est invalide ;
- `400 Bad Request` si l'utilisateur existe deja ou si l'insertion echoue.

Exemple `curl` :

```bash
curl -X POST http://localhost:8002/register \
  -H "Content-Type: application/json" \
  -d '{
    "name":"alice",
    "email":"alice@example.com",
    "password":"secret-password"
  }'
```

### `POST /login`

Route publique soumise au rate limit par IP.

Requete :

```json
{
  "name": "alice",
  "password": "secret-password"
}
```

Reponse de succes :

```json
{
  "token": "<jwt>"
}
```

Caracteristiques du token :

- algorithme `HS256` ;
- expiration a `1 heure` ;
- issuer fixe : `http://localhost:8002/` ;
- audience fixe : `your-api-identifier`.

Erreurs possibles :

- `400 Bad Request` si le JSON est invalide ;
- `401 Unauthorized` si les identifiants sont invalides ;
- `500 Internal Server Error` si la signature du JWT echoue.

Exemple `curl` :

```bash
curl -X POST http://localhost:8002/login \
  -H "Content-Type: application/json" \
  -d '{
    "name":"alice",
    "password":"secret-password"
  }'
```

### `POST /analyze`

Route protegee par JWT et soumise a un rate limit par token.

Headers requis :

```http
Authorization: Bearer <jwt>
Content-Type: application/json
```

Requete :

```json
{
  "log": "ERROR dial tcp 127.0.0.1:5432: connection refused"
}
```

Reponse de succes :

```json
{
  "cause": "Service inaccessible",
  "solution": "Verifier que le service est demarre et le port correct",
  "cached": false
}
```

Erreurs possibles :

- `400 Bad Request` si `log` est vide ;
- `401 Unauthorized` si le token est absent, invalide ou expire ;
- `429 Too Many Requests` si le rate limit est depasse.

Exemple `curl` :

```bash
curl -X POST http://localhost:8002/analyze \
  -H "Authorization: Bearer <jwt>" \
  -H "Content-Type: application/json" \
  -d '{
    "log":"ERROR dial tcp 127.0.0.1:5432: connection refused"
  }'
```

### Format des erreurs

Les handlers retournent généralement le format suivant :

```json
{
  "success": false,
  "error": "Invalid Credentials",
  "code": 401
}
```

## Logique d'analyse

La logique se trouve principalement dans `internal/service/analyser.go`.

### Mots-cles consideres comme erreurs

Un log est traite seulement s'il contient au moins un de ces motifs, sans tenir compte de la casse :

- `error`
- `panic`
- `fatal`
- `refused`
- `timeout`

Si aucun de ces mots-cles n'est present, `POST /analyze` repond quand meme en `200 OK` avec :

```json
{
  "cause": "",
  "solution": "",
  "cached": false
}
```

### Regle offline integree

Si le log contient `connection refused`, LogSolver renvoie directement :

- cause : `Service inaccessible`
- solution : `Vérifier que le service est démarré et le port correct`

Cette regle ne depend ni de Redis ni de Gemini.

### Cache Redis

Avant d'interroger l'IA, LogSolver :

1. calcule un hash SHA-1 du log ;
2. verifie si le log a deja ete vu ;
3. essaie de lire une solution en cache ;
4. renvoie la solution cachee si elle existe.

### Fallback IA

Si aucune solution n'est trouvee en cache et qu'aucune regle offline ne matche, le projet appelle Gemini avec un prompt demandant un JSON de la forme :

```json
{
  "cause": "...",
  "fix": "..."
}
```

Le resultat Gemini est ensuite mis en cache dans Redis.

## Persistance et cache

### SQLite

La base SQLite est geree par `internal/repository/store.go`.

Schema cree automatiquement :

```sql
CREATE TABLE IF NOT EXISTS users(
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    name TEXT NOT NULL,
    email TEXT NOT NULL UNIQUE,
    password TEXT NOT NULL,
    created_at DATETIME DEFAULT CURRENT_TIMESTAMP
);
```

Comportements notables :

- les mots de passe sont hashes avec `bcrypt` ;
- `email` est unique ;
- le fichier de base par defaut est `logServer.db` ;
- le chemin peut etre surcharge avec `SQLITE_DSN`.

### Redis

Redis est utilise pour :

- le cache des solutions ;
- la detection des doublons ;
- le rate limit des routes publiques.

Prefixes de cles :

- `logsolver:error:<sha1>` pour marquer un log deja vu ;
- `logsolver:fix:<sha1>` pour stocker `cause` et `solution` ;
- `rate:<ip>` pour le rate limit des routes publiques.

Duree de vie actuelle :

- `5 minutes` pour les marqueurs de doublons ;
- `5 minutes` pour les solutions ;
- la fenetre des routes publiques depend du parametre passe au routeur ;
- au runtime normal, `/login` et `/register` sont limites a `5 requetes par seconde`.

Configuration de connexion par defaut :

- adresse : `localhost:6379` ;
- mot de passe : vide ;
- base : `0` ;
- protocole : `2`.

## Securite et limitations de debit

### Authentification

- JWT signes en `HS256`.
- Secret lu depuis `JWT_APP_KEY`.
- Verification de l'issuer et de l'audience dans le middleware.

### Rate limiting public

Les routes publiques `/login` et `/register` utilisent Redis et limitent par IP :

- limite configuree dans `main.go` : `5` requetes ;
- fenetre configuree dans `main.go` : `1 seconde`.

### Rate limiting protege

La route `/analyze` utilise un limiteur en memoire base sur le token JWT :

- `rate.NewLimiter(1, 20)` ;
- cela correspond a environ `1 requete/seconde` avec un `burst` initial de `20`.

Un nettoyage des clients inactifs est lance toutes les `3 minutes`, et supprime les entrees inactives depuis plus de `5 minutes`.

## Tests

Le projet contient :

- des tests unitaires sur les handlers ;
- des tests unitaires sur les middlewares ;
- des tests unitaires sur SQLite et Redis ;
- des tests d'integration HTTP sur le routeur complet ;
- un benchmark sur la lecture de la derniere ligne d'un log.

Commandes utiles :

```bash
go test ./...
```

```bash
go test ./tests -bench .
```

Notes :

- les tests Redis utilisent `miniredis` ;
- les tests SQLite utilisent une base en memoire ou temporaire ;
- les tests n'ont pas besoin d'appeler Gemini pour couvrir le flux principal.

## Limitations actuelles

Le README documente volontairement l'etat reel du code, y compris ses contraintes actuelles :

- le fichier `.env` depend du repertoire courant de lancement ;
- la brique `watcher` existe mais n'est pas connectee au serveur principal ;
- les operations de lecture/suppression d'utilisateur existent dans le repository mais ne sont pas exposees en HTTP ;
- lors d'une premiere analyse par fallback IA, la solution renvoyee immediatement par l'endpoint peut etre incoherente ; la bonne valeur est en revanche mise en cache pour les appels suivants ;
- le cache Redis est purge au demarrage, ce qui supprime les resultats precedents.

## Pistes d'amelioration

- exposer une specification OpenAPI ou Swagger ;
- brancher le watcher de logs au serveur ou l'isoler dans un binaire dedie ;
- corriger le retour de `solution` lors du premier fallback IA ;
- ajouter de vrais logs applicatifs structures ;
- ajouter du tracing et des metriques.
