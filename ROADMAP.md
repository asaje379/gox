# GoAdminX Roadmap

Cette roadmap transforme le cahier des charges en plan d'implementation progressif. Le principe directeur est simple: livrer d'abord un generateur Go minimal, compilable et testable, puis ajouter les modules transverses sans creer deux moteurs differents entre la CLI, l'admin et le mode web.

## Objectif produit

GoAdminX doit devenir une CLI Go inspiree de `django-admin`, capable de generer une application backend complete avec Gin, GORM, PostgreSQL, auth, RBAC, admin HTMX, CRUD, securite de base, worker asynchrone, stockage centralise, realtime SSE, imports/exports, cache Redis et diagnostics.

## Definition du MVP

Le MVP est atteint quand un developpeur peut executer ce parcours de bout en bout:

```sh
gox create app sycorem-api --db postgres --orm gorm --web gin
cd sycorem-api
cp .env.example .env
docker compose up -d
gox create model Taxpayer name:string email:string phone:string
gox create crud Taxpayer --admin --api --soft-delete
gox migrate
gox create admin-user
gox serve
```

Le projet genere doit compiler, demarrer, exposer `/healthz`, `/readyz`, `/docs`, `/admin`, les routes auth, les routes CRUD generees et un worker minimal utilisable.

## Protocole de suivi

Chaque phase doit rester reprise proprement apres une pause ou un changement de contexte. Pour ca, la roadmap sert aussi de checklist de validation.

Regles obligatoires a la fin de chaque phase:

- [ ] Mettre a jour les cases de la phase dans cette roadmap.
- [ ] Ecrire ou mettre a jour les tests correspondant au changement.
- [ ] Executer les tests pertinents, au minimum `go test ./...` quand le module Go existe.
- [ ] Corriger les echecs avant de terminer la phase.
- [ ] Verifier `git status --short`.
- [ ] Committer la phase avec un message clair.
- [ ] Noter dans la reponse finale les tests executes et le hash du commit.

Convention de statut:

- `[ ]` pas commence.
- `[~]` en cours.
- `[x]` termine et valide.
- `[!]` bloque, avec la raison notee dans la phase.

## Tableau de suivi des phases

- [x] Phase 0 - Fondations du repo.
- [x] Phase 1 - `create app` minimal compilable.
- [x] Phase 2 - Health checks et readiness.
- [x] Phase 3 - Authentification.
- [x] Phase 4 - RBAC et permissions.
- [x] Phase 5 - Securite de base.
- [x] Phase 6 - Swagger protege.
- [x] Phase 7 - Generateur model et CRUD.
- [x] Phase 8 - Admin HTMX minimal.
- [x] Phase 9 - Worker et jobs async.
- [x] Phase 10 - Module fichiers centralise.
- [x] Phase 11 - Realtime SSE.
- [x] Phase 12 - Imports CSV/Excel.
- [x] Phase 13 - Exports CSV/Excel/PDF.
- [x] Phase 14 - Cache Redis.
- [x] Phase 15 - Retention et nettoyage.
- [x] Phase 16 - `doctor` assiste par IA.
- [x] Phase 17 - CLI en mode web.

## Phase 0 - Fondations du repo

Statut: [x] termine et valide

Priorite: haute

Objectif: poser un socle de developpement propre pour la CLI elle-meme.

Livrables:

- [x] Module Go racine `gox`.
- [x] Structure interne de la CLI avec Cobra.
- [x] Commande racine `gox`.
- [x] Pipeline local minimal: format, test, lint basique si disponible.
- [x] Documentation initiale: `README.md`, `FRAMEWORK.README.md`, `AGENTS.md`.
- [x] Convention de templates pour les projets generes.

Taches:

- [x] Initialiser `go.mod`.
- [x] Ajouter Cobra et organiser `cmd/gox`.
- [x] Creer `internal/cli` pour les commandes.
- [x] Creer `internal/generator` pour le rendu de templates.
- [x] Creer `templates/app` pour le squelette d'application.
- [x] Ajouter tests unitaires du moteur de generation.

Critere d'acceptation:

- [x] `go test ./...` passe.
- [x] `go run ./cmd/gox --help` affiche l'aide.
- [x] Le repo contient une documentation courte expliquant l'architecture du generateur.

Validation de fin de phase:

- [x] Roadmap mise a jour.
- [x] Tests ecrits ou ajustes.
- [x] Tests executes.
- [x] Commit cree.

## Phase 1 - `create app` minimal compilable

Statut: [x] termine et valide

Priorite: haute

Objectif: generer une application Gin/GORM/PostgreSQL minimale mais propre.

Livrables:

- [x] Commande `gox create app <name>`.
- [x] Projet genere avec `cmd/server/main.go`.
- [x] Configuration `.env.example`.
- [x] Connexion PostgreSQL via GORM.
- [x] Router Gin.
- [x] Middleware request ID.
- [x] Structured logging minimal.
- [x] Dockerfile et `docker-compose.yml`.
- [x] Makefile du projet genere.

Taches:

- [x] Definir les options de `create app`: `--db`, `--orm`, `--web`, `--module`.
- [x] Rendre le template projet depuis `templates/app`.
- [x] Generer `go.mod` avec le module cible.
- [x] Ajouter bootstrap config, database et router.
- [x] Ajouter `docker-compose.yml` avec PostgreSQL.
- [x] Ajouter tests de generation sur arborescence attendue.

Critere d'acceptation:

- [x] `gox create app testapp` cree un dossier complet.
- [x] `go test ./...` passe dans le projet genere.
- [ ] `go run ./cmd/server` demarre si PostgreSQL est disponible.

Validation de fin de phase:

- [x] Roadmap mise a jour.
- [x] Tests ecrits ou ajustes.
- [x] Tests executes.
- [x] Commit cree.

## Phase 2 - Health checks et readiness

Statut: [x] termine et valide

Priorite: haute

Objectif: rendre l'application generee observable des le debut.

Livrables:

- [x] Routes `GET /healthz` et `GET /readyz`.
- [x] Commande `gox health`.
- [x] Option `gox health --wait --timeout 60s --json`.
- [x] Checks PostgreSQL et Redis conditionnel.
- [x] Route admin future `GET /admin/system/health` reservee.

Taches:

- [x] Ajouter module `internal/health` dans le projet genere.
- [x] Ajouter registry de checks.
- [x] Implementer check serveur et check PostgreSQL.
- [x] Ajouter client health dans la CLI.
- [x] Standardiser les codes de sortie pour CI/CD.

Critere d'acceptation:

- [x] `/healthz` repond meme si les dependances externes sont indisponibles.
- [x] `/readyz` retourne non pret si PostgreSQL est indisponible.
- [x] `gox health --wait` attend correctement les dependances.

Validation de fin de phase:

- [x] Roadmap mise a jour.
- [x] Tests ecrits ou ajustes.
- [x] Tests executes.
- [x] Commit cree.

## Phase 3 - Authentification

Statut: [x] termine et valide

Priorite: haute

Objectif: fournir une auth prete a l'emploi dans chaque app generee.

Livrables:

- [x] Module `internal/modules/auth`.
- [x] Modele user minimal.
- [x] Inscription.
- [x] Login email/mot de passe.
- [x] JWT access token.
- [x] Refresh token.
- [x] Logout par revocation.
- [x] Mot de passe oublie.
- [x] Reset password.
- [x] Verification email.
- [x] Commande `gox create admin-user`.

Taches:

- [x] Ajouter tables `users`, `refresh_tokens`, `password_resets`, `email_verifications`.
- [x] Ajouter helpers JWT.
- [x] Ajouter hash password bcrypt ou argon2id.
- [x] Ajouter handlers auth.
- [x] Ajouter middleware auth.
- [x] Ajouter tests handlers et services.

Critere d'acceptation:

- [x] Un utilisateur peut s'inscrire, se connecter, rafraichir son token et se deconnecter.
- [x] Un super utilisateur peut etre cree via CLI.

Validation de fin de phase:

- [x] Roadmap mise a jour.
- [x] Tests ecrits ou ajustes.
- [x] Tests executes.
- [x] Commit cree.

## Phase 4 - RBAC et permissions

Statut: [x] termine et valide

Priorite: haute

Objectif: fournir une autorisation inspiree de Django.

Livrables:

- [x] Modules `users`, `groups`, `permissions`.
- [x] Tables user-group et group-permission.
- [x] Middleware `RequirePermission`.
- [x] Middleware `RequireGroup`.
- [x] Permissions CRUD generees par ressource.

Taches:

- [x] Ajouter modeles systeme.
- [x] Ajouter seed permissions de base.
- [x] Ajouter services de resolution permissions utilisateur.
- [x] Ajouter middlewares.
- [x] Ajouter tests de permissions.

Critere d'acceptation:

- [x] Un utilisateur sans permission ne peut pas acceder a une route protegee.
- [x] Les permissions generees suivent le format `resource.action`.

Validation de fin de phase:

- [x] Roadmap mise a jour.
- [x] Tests ecrits ou ajustes.
- [x] Tests executes.
- [x] Commit cree.

## Phase 5 - Securite de base

Statut: [x] termine et valide

Priorite: haute

Objectif: activer des defaults raisonnables sans compliquer le developpement local.

Livrables:

- [x] Security headers type Helmet.
- [x] CORS configurable.
- [x] Rate limiting global.
- [x] Rate limiting login.
- [x] Rate limiting OTP.
- [x] Request ID.
- [x] Recovery avec masquage des erreurs en production.
- [x] Table `error_logs` pour erreurs 500 et panic.

Taches:

- [x] Ajouter middlewares `security_headers`, `cors`, `rate_limit`, `recovery`.
- [x] Ajouter configuration env.
- [x] Ajouter module `error_logs`.
- [x] Capturer stack trace, route, methode, request ID et user si disponible.
- [x] Masquer headers et payloads sensibles.

Critere d'acceptation:

- [x] Une panic retourne une erreur propre au client.
- [x] L'erreur est persistee dans `error_logs`.
- [x] Les headers de securite attendus sont presents.

Validation de fin de phase:

- [x] Roadmap mise a jour.
- [x] Tests ecrits ou ajustes.
- [x] Tests executes.
- [x] Commit cree.

## Phase 6 - Swagger protege

Statut: [x] termine et valide

Priorite: haute

Objectif: fournir une documentation API utilisable et protegee.

Livrables:

- [x] Route `/docs`.
- [x] Basic Auth configurable.
- [x] Activation/desactivation par variable d'environnement.
- [x] Annotations generees pour auth et CRUD.

Taches:

- [x] Choisir l'outil Swagger Go.
- [x] Ajouter template et config.
- [x] Proteger `/docs`.
- [x] Generer les annotations dans les handlers CRUD.

Critere d'acceptation:

- [x] `/docs` est inaccessible sans Basic Auth si active.
- [x] Les endpoints auth et CRUD apparaissent dans Swagger.

Validation de fin de phase:

- [x] Roadmap mise a jour.
- [x] Tests ecrits ou ajustes.
- [x] Tests executes.
- [x] Commit cree.

## Phase 7 - Generateur model et CRUD

Statut: [x] termine et valide

Priorite: haute

Objectif: generer les modules metier a partir d'une commande simple.

Livrables:

- [x] `gox create model Product name:string price:float`.
- [x] `gox create crud Product --admin --api --soft-delete`.
- [x] Module genere avec `model.go`, `dto.go`, `repository.go`, `service.go`, `handler.go`, `routes.go`, `permissions.go`, `admin.go`, tests.
- [x] Endpoints REST complets.
- [x] Soft delete, restore et force delete optionnels.
- [x] Pagination, recherche, tri et `page=0`.
- [x] Documentation OpenAPI automatiquement injectee pour chaque CRUD genere.

Taches:

- [x] Definir parser de champs CLI.
- [x] Mapper types CLI vers types Go/GORM.
- [x] Generer modele GORM.
- [x] Generer repository/service/handler.
- [x] Ajouter registration routes.
- [x] Ajouter migration ou auto-migration.
- [x] Ajouter les chemins OpenAPI concrets lors de `gox create crud`.
- [x] Ajouter tests de generation et tests projet genere.

Critere d'acceptation:

- [x] Le CRUD genere compile.
- [x] Les endpoints REST fonctionnent.
- [x] Les permissions CRUD sont creees.
- [x] Les listes suivent le format standard `data` + `meta`.
- [x] Les endpoints CRUD generes apparaissent dans Swagger avec leurs chemins reels.

Validation de fin de phase:

- [x] Roadmap mise a jour.
- [x] Tests ecrits ou ajustes.
- [x] Tests executes.
- [x] Commit cree.

## Phase 8 - Admin HTMX minimal

Statut: [x] termine et valide

Priorite: haute

Objectif: livrer un backoffice utilisable sur `/admin`.

Livrables:

- [x] Login admin.
- [x] Dashboard.
- [x] Sidebar des modeles administrables.
- [x] Users, groups, permissions.
- [x] Liste, recherche, pagination, create, edit, delete.
- [x] Vue des erreurs 500.
- [x] Traduction interface `en/fr`.
- [x] Theming `light`, `system`, `dark`.
- [x] Styles reutilisables et coherents pour dashboard admin.

Taches:

- [x] Ajouter templates Go/HTMX.
- [x] Ajouter session ou auth admin.
- [x] Ajouter registry des modeles administrables.
- [x] Generer `admin.go` pour chaque CRUD.
- [x] Ajouter routes admin minimales.
- [x] Ajouter preferences langue/theme persistables.
- [x] Ajouter tests admin et tests de generation CRUD admin.

Critere d'acceptation:

- [x] `/admin` affiche dashboard + users + groups + permissions.
- [x] Un CRUD genere apparait dans l'admin.
- [x] Une ressource peut etre creee, modifiee et supprimee depuis l'admin.
- [x] L'interface admin peut basculer entre anglais et francais.
- [x] L'interface admin respecte `light`, `system` et `dark`.

Validation de fin de phase:

- [x] Roadmap mise a jour.
- [x] Tests ecrits ou ajustes.
- [x] Tests executes.
- [x] Commit cree.

## Phase 9 - Worker et jobs async

Statut: [x] termine et valide

Priorite: haute

Objectif: eviter les requetes HTTP bloquantes pour les traitements longs.

Livrables:

- [x] Redis broker V1.
- [x] Fallback PostgreSQL documente.
- [x] Table `jobs`.
- [x] `gox worker`.
- [x] `gox create task SendWelcomeEmail`.
- [x] Retry/backoff.
- [x] Dashboard admin jobs.

Taches:

- [x] Ajouter `internal/queue`.
- [x] Ajouter broker Redis.
- [x] Ajouter worker process `cmd/worker/main.go`.
- [x] Ajouter registry de jobs.
- [x] Generer task avec payload et handler.
- [x] Persister statuts et logs.
- [x] Ajouter tests queue, worker et generation task.

Critere d'acceptation:

- [x] Une task generee peut etre publiee, consommee et suivie en DB.
- [x] Le worker peut etre lance separement.

Validation de fin de phase:

- [x] Roadmap mise a jour.
- [x] Tests ecrits ou ajustes.
- [x] Tests executes.
- [x] Commit cree.

## Phase 10 - Module fichiers centralise

Statut: [x] termine et valide

Priorite: haute

Objectif: interdire la dispersion des uploads et downloads.

Livrables:

- [x] `internal/modules/files`.
- [x] Drivers `disk-storage` et `s3-storage`.
- [x] Interface `Put`, `Get`, `Delete`, `Exists`, `TemporaryURL`.
- [x] Table `files`.
- [x] Validation taille, extension, mime type, visibilite.

Taches:

- [x] Ajouter modele `files`.
- [x] Ajouter driver disk.
- [x] Ajouter interface s3 et implementation.
- [x] Ajouter handlers upload/download.
- [x] Ajouter integration avec jobs, imports et exports.
- [x] Ajouter tests stockage, service et routes.

Critere d'acceptation:

- [x] Un fichier peut etre uploade, trace en DB, relu et supprime via le module unique.

Validation de fin de phase:

- [x] Roadmap mise a jour.
- [x] Tests ecrits ou ajustes.
- [x] Tests executes.
- [x] Commit cree.

## Phase 11 - Realtime SSE

Statut: [x] termine et valide

Priorite: haute

Objectif: fournir une route unique pour notifications et progression.

Livrables:

- [x] `GET /api/realtime/events?auth_token=...`.
- [x] Token court genere depuis route protegee.
- [x] Canaux `user:{id}`, `job:{id}`, `admin`.
- [x] Heartbeat.
- [x] Support `Last-Event-ID` lorsque possible.

Taches:

- [x] Ajouter module `realtime`.
- [x] Ajouter generation token court.
- [x] Ajouter hub SSE mono-instance.
- [x] Ajouter option Redis Pub/Sub pour scale horizontal.
- [x] Brancher progression jobs.
- [x] Ajouter tests hub, token et handlers SSE.

Critere d'acceptation:

- [x] Une progression de job peut etre diffusee via SSE.

Validation de fin de phase:

- [x] Roadmap mise a jour.
- [x] Tests ecrits ou ajustes.
- [x] Tests executes.
- [x] Commit cree.

## Phase 12 - Imports CSV/Excel

Statut: [x] termine et valide

Priorite: moyenne

Objectif: standardiser les imports volumineux en deux temps.

Livrables:

- [x] `gox create importer Products --source csv,excel`.
- [x] Upload via module fichiers.
- [x] Parsing async worker.
- [x] Table temporaire.
- [x] Preview et validation.
- [x] Progression SSE.

Taches:

- [x] Ajouter modeles imports.
- [x] Ajouter parser CSV.
- [x] Ajouter parser Excel.
- [x] Ajouter stockage temporaire.
- [x] Ajouter validation ligne par ligne.
- [x] Ajouter endpoints progress et confirmation.
- [x] Ajouter tests importer, parser et handlers.

Critere d'acceptation:

- [x] Un import CSV peut etre uploade, parse, valide et confirme sans bloquer HTTP.

Validation de fin de phase:

- [x] Roadmap mise a jour.
- [x] Tests ecrits ou ajustes.
- [x] Tests executes.
- [x] Commit cree.

## Phase 13 - Exports CSV/Excel/PDF

Statut: [x] termine et valide

Priorite: moyenne

Objectif: generer des exports asynchrones et telechargeables.

Livrables:

- [x] `gox create exporter Products --format csv,excel,pdf`.
- [x] Jobs export.
- [x] Stockage via module fichiers.
- [x] Lien temporaire.
- [x] Notification email optionnelle.

Taches:

- [x] Ajouter modeles exports.
- [x] Ajouter generateur CSV.
- [x] Ajouter generateur Excel.
- [x] Ajouter generateur PDF.
- [x] Ajouter policies d'expiration.
- [x] Ajouter tests exporter, generation et handlers.

Critere d'acceptation:

- [x] Un export CSV peut etre demande, genere en worker et telecharge via lien securise.

Validation de fin de phase:

- [x] Roadmap mise a jour.
- [x] Tests ecrits ou ajustes.
- [x] Tests executes.
- [x] Commit cree.

## Phase 14 - Cache Redis

Statut: [x] termine et valide

Priorite: moyenne

Objectif: permettre le cache explicite des routes publiques ou peu changeantes.

Livrables:

- [x] Module `cache`.
- [x] Helper `WithCache(ttl, keyBuilder)`.
- [x] Invalidation par tags.
- [x] Header `X-Cache: HIT/MISS`.

Taches:

- [x] Ajouter client Redis cache.
- [x] Ajouter middleware/helper.
- [x] Ajouter strategie de tags.
- [x] Ajouter invalidation CRUD.
- [x] Ajouter tests cache hit/miss/invalidation.

Critere d'acceptation:

- [x] Une route eligible peut retourner un `HIT` puis etre invalidee apres mutation.

Validation de fin de phase:

- [x] Roadmap mise a jour.
- [x] Tests ecrits ou ajustes.
- [x] Tests executes.
- [x] Commit cree.

## Phase 15 - Retention et nettoyage

Statut: [x] termine et valide

Priorite: moyenne

Objectif: supprimer proprement donnees temporaires, exports et logs expirables.

Livrables:

- [x] Policies par type: uploads temporaires, imports, exports, jobs, audit logs.
- [x] Tache planifiee interne.
- [x] Marquage DB des fichiers supprimes.

Taches:

- [x] Ajouter config retention.
- [x] Ajouter job de cleanup.
- [x] Ajouter suppression stockage + DB.
- [x] Ajouter logs admin.
- [x] Ajouter tests retention et cleanup fichiers expires.

Critere d'acceptation:

- [x] Les fichiers expires sont supprimes du stockage et marques en DB.

Validation de fin de phase:

- [x] Roadmap mise a jour.
- [x] Tests ecrits ou ajustes.
- [x] Tests executes.
- [x] Commit cree.

## Phase 16 - `doctor` assiste par IA

Statut: [x] termine et valide

Priorite: moyenne

Objectif: diagnostiquer les projets generes selon les conventions du framework.

Livrables:

- [x] `gox doctor`.
- [x] `gox doctor --scope auth|crud|admin|queue|storage|security`.
- [x] `gox doctor --from-errors`.
- [x] `gox doctor --fix` avec confirmation.
- [x] Prompts versionnes.

Taches:

- [x] Ajouter checks structurels sans IA.
- [x] Ajouter collecte contexte projet.
- [x] Ajouter analyse des erreurs 500.
- [x] Ajouter prompts framework.
- [x] Ajouter mode rapport.
- [x] Ajouter mode fix encadre.

Critere d'acceptation:

- [x] `gox doctor` produit un rapport utile sans modifier le projet.
- [x] `--fix` affiche un diff et demande confirmation avant ecriture.

Validation de fin de phase:

- [x] Roadmap mise a jour.
- [x] Tests ecrits ou ajustes.
- [x] Tests executes.
- [x] Commit cree.

## Phase 17 - CLI en mode web

Statut: [x] termine et valide

Priorite: basse a moyenne

Objectif: guider visuellement la construction et l'execution de commandes.

Livrables:

- [x] `gox web`.
- [x] UI locale sur localhost.
- [x] Liste des commandes, arguments, options et defaults.
- [x] Generation de commande equivalente.
- [x] Execution avec logs streamés.
- [x] Confirmations pour commandes sensibles.

Taches:

- [x] Ajouter schema declaratif des commandes CLI.
- [x] Generer formulaires depuis le schema.
- [x] Ajouter serveur local.
- [x] Streamer logs d'execution.
- [x] Ajouter confirmations destructives.

Critere d'acceptation:

- [x] Une commande `create app` peut etre construite et executee depuis l'interface web locale.

Validation de fin de phase:

- [x] Roadmap mise a jour.
- [x] Tests ecrits ou ajustes.
- [x] Tests executes.
- [x] Commit cree.

## Ordre de construction recommande

- [ ] Phase 0 - Fondations du repo.
- [ ] Phase 1 - `create app` minimal.
- [ ] Phase 2 - Health checks.
- [ ] Phase 3 - Authentification.
- [ ] Phase 4 - RBAC.
- [ ] Phase 5 - Securite de base.
- [ ] Phase 6 - Swagger.
- [ ] Phase 7 - Model et CRUD.
- [ ] Phase 8 - Admin HTMX.
- [ ] Phase 9 - Worker et jobs.
- [ ] Phase 10 - Module fichiers.
- [ ] Phase 11 - Realtime SSE.
- [ ] Phase 16 - `doctor` diagnostic simple.
- [ ] Phase 12 - Imports.
- [ ] Phase 13 - Exports.
- [ ] Phase 14 - Cache Redis.
- [ ] Phase 15 - Retention.
- [ ] Phase 17 - CLI web.

## Risques principaux

- Le perimetre est large: le MVP doit rester concentre sur une application generee compilable et extensible.
- L'admin dynamique peut devenir complexe si les relations avancees sont incluses trop tot.
- Les migrations doivent etre clarifiees avant de multiplier les modules generes.
- `page=0` doit etre limite ou reserve aux exports pour eviter les abus sur gros volumes.
- Le mode web doit rester un wrapper local de la CLI, pas un moteur parallele.
- `doctor --fix` doit rester encadre par confirmation et diff lisible.

## Prochaine etape technique

La roadmap MVP est implementee jusqu'a la Phase 17. Les prochaines actions techniques sont:

- Stabiliser le parcours MVP de bout en bout sur une application generee.
- Verifier les migrations et le demarrage avec PostgreSQL reel.
- Preparer une passe de documentation et de release.
