# MultiClaude

Fenêtre locale pour suivre d'un coup d'œil tous tes projets et threads Claude : vue mosaïque ou liste, filtres (en cours, t'attendent, à relire, terminés), pourcentage d'avancement, étape en cours, et un bouton **Répondre** qui ouvre le thread dans ton app Claude pour Mac, déjà connectée. Tu y réponds au clavier ou en dictée.

Go + [Wails v3](https://v3.wails.io) pour la fenêtre native, PostgreSQL pour le stockage.

## Pourquoi ce fonctionnement

Aucune API publique ne permet à un compte Pro ou Max de lire ou d'écrire dans les projets claude.ai. Les threads publient donc eux-mêmes leur état sur la branche `status` de ce dépôt, que l'app récupère toutes les 30 secondes (voir [docs/convention-etat.md](docs/convention-etat.md)), et la réponse passe par la vraie page claude.ai, pour que tes messages comptent comme venant de toi. Avec un abonnement Enterprise, la Compliance API pourrait remplacer l'auto‑déclaration en lecture.

## Installation sur Mac

```sh
xcode-select --install          # compilateur C, requis par Wails
brew install go postgresql@16
brew services start postgresql@16
make db                          # crée la base « multiclaude »
make demo                        # facultatif : deux fiches d'exemple
make app                         # installe ~/Applications/MultiClaude.app
```

Lance ensuite MultiClaude depuis Spotlight (cmd + espace) ; clic droit sur l'icône du Dock → Options → Garder dans le Dock pour l'y épingler. `make run` lance l'app sans l'installer.

PostgreSQL Homebrew écoute ici sur le port 5433 (plusieurs projets partagent ce serveur).

Configuration par variables d'environnement :

| Variable | Défaut |
|---|---|
| `MULTICLAUDE_DATABASE_URL` | `postgres://localhost:5433/multiclaude?sslmode=disable` |
| `MULTICLAUDE_STATUS_DIR` | `~/MultiClaude/status` |
| `MULTICLAUDE_STATUS_REPO` | `Anarion25/multiclaude` (vide pour désactiver la synchronisation) |
| `MULTICLAUDE_STATUS_BRANCH` | `status` |
| `MULTICLAUDE_REPLY` | `claude-app` (app Claude), `browser` (navigateur) ou `window` (fenêtre intégrée, connexion claude.ai à faire une fois) |

Les migrations s'appliquent au démarrage.

## Tests

```sh
createdb -p 5433 multiclaude_test
MULTICLAUDE_TEST_DATABASE_URL=postgres://localhost:5433/multiclaude_test?sslmode=disable make test
```

## Limites connues

- Si l'app Claude n'ouvre pas le thread demandé, MultiClaude se rabat sur le navigateur.
- En mode `window`, la fenêtre intégrée a sa propre session claude.ai : connecte‑toi une fois par e‑mail et tape le **code** affiché après le clic sur le lien (le lien seul connecte le navigateur, pas l'app).
- Un thread n'apparaît que s'il applique la convention de publication.
