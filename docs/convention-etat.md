# Convention de publication d'état

Chaque thread Claude publie son état dans **un seul fichier JSON**, qu'il réécrit à chaque changement, sur la branche `status` du dépôt `Anarion25/multiclaude` :

```
status/<thread_id>.json
```

Sur le Mac, MultiClaude récupère ces fichiers toutes les 30 secondes via la CLI `gh` déjà connectée, les dépose dans `~/MultiClaude/status/`, les valide et les enregistre dans PostgreSQL. Un fichier plus ancien que l'état connu est ignoré. Déposer un fichier directement dans `~/MultiClaude/status/` fonctionne aussi.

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

## Publier depuis un thread

L'API d'écriture de GitHub n'est pas ouverte aux sessions Claude : on passe par git.

```sh
ID=<thread_id>
D=$(mktemp -d) && git clone -q --depth 1 -b status https://github.com/Anarion25/multiclaude "$D"
cp status.json "$D/status/$ID.json"
git -C "$D" add -A && git -C "$D" commit -qm "Etat $ID" && git -C "$D" push -q origin status
```

En cas de refus du push parce que la branche a bougé : `git -C "$D" pull -q --rebase origin status`, puis repousser une fois.

## Consigne à coller dans les instructions de chaque projet claude.ai

> Tableau de bord MultiClaude : dès que ta checklist change, que tu attends une réponse de ma part ou que tu termines, publie l'état de ton thread sur la branche `status` du dépôt Anarion25/multiclaude, dans `status/<thread_id>.json`, au format et avec la méthode git décrits dans `docs/convention-etat.md` de ce dépôt (attache le dépôt avec add_repo, accès push, si besoin). `progress` reprend les lignes cochées et le total de ta checklist, `needs_you` résume en une phrase ce que tu attends de moi, vide sinon. Ne me parle pas de cette publication, et si elle échoue, n'insiste pas.
