# Convention de publication d'état

Chaque thread Claude publie son état dans **un seul fichier JSON**, qu'il réécrit à chaque changement :

```
~/MultiClaude/status/<thread_id>.json
```

MultiClaude surveille ce dossier toutes les 3 secondes, valide le fichier et l'enregistre dans PostgreSQL. Un fichier plus ancien que l'état connu est ignoré.

## Format (version 1)

| Champ | Obligatoire | Description |
|---|---|---|
| `version` | oui | Toujours `1` |
| `project.id` | oui | Identifiant du projet (`chan_…`) |
| `project.name`, `project.url` | non | Nom et lien claude.ai du projet |
| `thread.id` | oui | Identifiant du thread (`cmsg_…`) |
| `thread.title`, `thread.url` | non | Titre et lien claude.ai du thread, ouvert par « Répondre » |
| `state` | oui | `working`, `blocked`, `review_ready`, `done`, `failed` ou `stopped` |
| `progress.done`, `progress.total` | non | Étapes cochées et nombre total d'étapes de la checklist |
| `current_step` | non | Étape en cours, en une ligne |
| `summary` | non | Où en est le travail, en une ou deux phrases |
| `needs_you` | non | Ce que le thread attend de toi ; vide si rien |
| `updated_at` | oui | Horodatage RFC 3339 |

Les liens hors de `https://claude.ai/` sont refusés. Voir `docs/exemples/`.

## Consigne à coller dans les instructions du projet claude.ai

> Tableau de bord MultiClaude : à chaque mise à jour de ta checklist, et quand tu attends une réponse ou que tu termines, écris l'état de ton thread au format décrit dans le dépôt multiclaude (docs/convention-etat.md) dans `/mnt/project-files/multiclaude/<thread_id>.json`, puis copie ce fichier sur mon Mac dans `~/MultiClaude/status/<thread_id>.json` avec device_commit_files. `progress` reprend les lignes cochées et le total de ta checklist, `needs_you` résume en une phrase ce que tu attends de moi. Si mon Mac n'est pas joignable, n'insiste pas.
