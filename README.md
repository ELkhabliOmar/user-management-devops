# UserDesk — TP DevOps full stack

Objectif : créer une application CRUD avant de concevoir des pipelines GitHub Actions
et GitLab CI. Les pipelines sont volontairement absents : ils constituent le prochain TP.

## Architecture

```text
Navigateur (http://localhost:8080)
               |
       Nginx API Gateway
        /              /api/*
      Angular          Go REST API
      (Nginx)          port 8080 interne
                            |
                       PostgreSQL 17
                       volume users-data
```

Un seul port est publié, sur l'interface locale de la machine. La gateway
route les requêtes HTTP, limite le débit de l'API et transmet les informations
de proxy. Angular utilise des URL relatives (/api/users), donc aucun CORS
n'est requis dans cette configuration. Nginx joue ici le rôle d'une gateway
légère, sans toutes les fonctionnalités d'un produit comme Kong.

## 1. Démarrage (Windows PowerShell ou Linux)

Prérequis : Docker avec Docker Compose v2, accès aux registres d'images et de
paquets au premier build. Sous Windows, Docker Desktop doit être démarré.
Le PC n'a pas besoin d'avoir Go, Node ou PostgreSQL installés pour lancer Compose.

Dans le terminal, à la racine du projet :

```powershell
docker version
docker compose version
docker compose up -d --build
docker compose ps
```

Ouvre **http://localhost:8080** et crée un utilisateur avec des données fictives.
Le premier build télécharge les images et dépendances. Le frontend est vide
au départ : les utilisateurs sont enregistrés en base au fur et à mesure.

Le statut de l'API, incluant la disponibilité de PostgreSQL :

```powershell
Invoke-RestMethod http://localhost:8080/api/health
```

Sur Linux : `curl http://localhost:8080/api/health`.

Pour consulter les logs :

```powershell
docker compose logs -f gateway backend frontend db
```

Ctrl+C arrête l'affichage des logs, pas les conteneurs.

Arrêter les services sans effacer les utilisateurs :

```powershell
docker compose down
```

Attention : `docker compose down -v` supprime également les volumes du projet
et les utilisateurs stockés dans la base. Ne l'utilise que pour une
réinitialisation de test volontaire.

## 2. Endpoints REST

| Méthode | URL | Fonction | Succès |
|---|---|---|---|
| GET | /api/health | Santé de l'API et de la base | 200 |
| GET | /api/users | Lister les utilisateurs | 200 |
| GET | /api/users/{id} | Lire un utilisateur | 200 |
| POST | /api/users | Créer un utilisateur | 201 |
| PUT | /api/users/{id} | Remplacer les données d'un utilisateur | 200 |
| DELETE | /api/users/{id} | Supprimer un utilisateur | 204 |

Un objet utilisateur : `{"id":1,"name":"Omar","email":"omar@example.com","role":"user"}`.

Les corps de POST et PUT contiennent **name**, **email** et **role** (sans id).
Le rôle est "user" ou "admin". L'API valide les entrées, normalise l'e-mail,
utilise des paramètres SQL et interdit les e-mails en double.

Les erreurs métier renvoient un objet JSON avec un champ "error".
Les principaux statuts : 400 (données invalides), 404 (utilisateur absent),
409 (e-mail déjà utilisé), 500 (erreur interne), 503 (base indisponible).
La gateway peut aussi produire 429 (limitation du débit) ou 502/504 si
le backend n'est pas joignable.

### Tester à la main sous PowerShell

```powershell
$base = "http://localhost:8080/api"

# CREATE
$body = @{
    name = "Omar"
    email = "omar@example.com"
    role = "user"
} | ConvertTo-Json
$user = Invoke-RestMethod -Method Post -Uri "$base/users" -ContentType "application/json" -Body $body
$id = $user.id

# READ
Invoke-RestMethod "$base/users"
Invoke-RestMethod "$base/users/$id"

# UPDATE (PUT)
$body = @{
    name = "Omar DevOps"
    email = "omar@example.com"
    role = "admin"
} | ConvertTo-Json
Invoke-RestMethod -Method Put -Uri "$base/users/$id" -ContentType "application/json" -Body $body

# DELETE — supprime uniquement l'utilisateur de test créé ci-dessus
Invoke-RestMethod -Method Delete -Uri "$base/users/$id"
```

### Tester automatiquement

Les tests HTTP Go utilisent un faux stockage en mémoire pour ne pas dépendre
de PostgreSQL et testent les statuts du CRUD et la validation.
Avec Go 1.22+ installé :

```powershell
cd backend
go mod tidy
go test -v ./...
go vet ./...
cd ..
```

Avec Node.js 22 installé :

```powershell
cd frontend
npm install
npm run typecheck
npm run build
cd ..
```

Avant ta future CI, conserve les fichiers `backend/go.sum` et
`frontend/package-lock.json` générés par ces commandes et ajoute-les à Git.
Le premier build Docker peut les créer dans son propre environnement, mais
ne les copie pas automatiquement sur ta machine. Une fois package-lock.json
ajouté, le Dockerfile utilise npm ci. Les versions et les images pourront être
épinglées plus finement pour la production.

Teste ensuite **toute la stack**, via la gateway, avec un script Node.js
sans dépendance externe. Le test crée un utilisateur fictif avec un e-mail
unique, le modifie, le supprime puis vérifie l'interface.

```powershell
node scripts/smoke.mjs
```

## 3. Structure

```text
user-management-devops/
  backend/
    main.go          # Serveur HTTP, configuration, connexion
    handlers.go      # Routes REST et validation
    store.go         # PostgreSQL et requêtes SQL
    handlers_test.go # Tests HTTP sans instance PostgreSQL
    go.mod
    Dockerfile
  frontend/
    src/app/         # Composant Angular + service HTTP
    src/styles.css   # Interface responsive
    package.json
    angular.json
    Dockerfile
    nginx.conf       # Serveur des fichiers Angular
  gateway/
    nginx.conf       # Routage /api/*, proxy, limite de débit
    Dockerfile
  scripts/
    smoke.mjs        # Test d'intégration complet
  compose.yaml
  .env.example
  .gitignore
```

## 4. Publication GitHub

Crée un dépôt vide **user-management-devops**, sans README automatique.
Après les tests, depuis la racine du projet :

```powershell
git init
git add .
git status
git commit -m "feat: add Go Angular user management application"
git branch -M main
git remote add origin https://github.com/TON-IDENTIFIANT/user-management-devops.git
git push -u origin main
```

Remplace TON-IDENTIFIANT par ton identifiant GitHub. N'ajoute jamais le fichier
.env, les clés privées ou des tokens au dépôt. Vérifie le résultat de
git status avant de faire le commit.

## 5. Prochain TP : la CI/CD

- CI backend : Go tests, go vet, compilation.
- CI frontend : npm ci, vérification TypeScript, build Angular.
- CI images : build des Dockerfiles, scan de vulnérabilités (Trivy).
- Validation : Docker Compose et tests d'intégration via la gateway.
- CD images : publication de versions immuables vers un registre.
- CD déploiement : Kubernetes (frontend, backend, gateway, accès DB),
  probes, configuration et secrets ; validation du rollout et rollback.
- Observabilité : métriques, logs et alertes.

Aucun workflow de CI/CD n'est fourni pour l'instant : réalise ces étapes
une à une après validation locale.

## 6. Limites et dépannage

Ce projet est un laboratoire local. Les rôles dans la table sont seulement
des informations affichées : ils ne contrôlent pas les accès. Il n'y a pas
d'authentification, d'autorisation, de HTTPS ou de gestion de mots de passe
utilisateur. La base utilise un secret de développement par défaut et
la connexion interne n'emploie pas TLS. Ne publie pas ce service sur Internet
et ne stocke pas de données personnelles réelles.

- Si le port 8080 est occupé, modifie le port hôte de gateway dans compose.yaml.
- Si le backend est unhealthy, vérifie `docker compose logs backend db`.
- Si une page renvoie 502, regarde `docker compose logs gateway backend frontend`.
- Si les dépendances ne s'installent pas, vérifie l'accès à Docker Hub, au proxy
  Go et au registre npm.
- Si tu changes le mot de passe PostgreSQL après le premier démarrage, le volume
  existant conserve l'ancien mot de passe. Pour un vrai environnement, il faut
  faire une rotation du mot de passe ; pour un TP jetable, recrée le volume
  seulement si tu acceptes de perdre les données.

Les sources sont fournies pour être lancées sur ta machine. Dans le workspace
de création, le compilateur Go, Docker et les dépendances Angular ne sont pas
disponibles : les builds et tests de bout en bout restent à exécuter.
