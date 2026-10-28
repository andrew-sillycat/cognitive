# Cognitive Gitea

Gitea is a backend repository service for CognitiveFactory. It owns Git repositories,
branches, reviews, tags and releases. It is not a second user-facing frontend: users
continue to use the Cognitive three-center UI, while CognitiveFactory remains responsible
for semantic parsing, validation, visualisation and runtime publishing.

## Start

```bash
cd /Users/andredw/workspace/cognitive/CognitiveFactory/deployment/gitea
docker compose -f compose.yml up -d
open http://127.0.0.1:3000
```

The first visit opens Gitea's installer. The compose file already supplies SQLite and
the local ports; create the first administrator in the installer.

## Check and stop

```bash
docker compose -f compose.yml ps
docker compose -f compose.yml logs -f gitea
docker compose -f compose.yml down
```

The named volumes `gitea-data` and `gitea-config` keep repositories and configuration
when the container is stopped. The ports bind to `127.0.0.1` only; production should
put Gitea on a private service network and expose only CognitiveFactory APIs.

## Connect CognitiveFactory

After creating a repository and an API token in Gitea, configure the backend
with these environment variables:

```bash
HARVEST_GITEA_URL=http://127.0.0.1:3000
HARVEST_GITEA_TOKEN=<token>
HARVEST_GITEA_OWNER=<owner>
HARVEST_GITEA_REPO=<repository>
HARVEST_GITEA_BRANCH=main
```

When configured, publishing a verified CognitiveFactory workspace writes an
immutable manifest under `releases/<workspace-id>/<release-id>.json` and
returns the resulting commit SHA to the UI. Without these variables, local
development keeps the workspace-backed release manifest and does not pretend
that a repository commit happened.
