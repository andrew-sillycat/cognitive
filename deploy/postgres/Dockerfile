# Cognitive kernel storage image: PostgreSQL 16 with every extension the
# §3 contract needs in one server, so TBox JSONB tables, object_heads CAS,
# Apache AGE graph and PostGIS geometry share a single transaction.
FROM postgis/postgis:16-3.7

# AGE tags on GitHub are release candidates for the PG16 line; the matching
# published Docker tag is release_PG16_1.6.0.
ARG AGE_SOURCE_TAG=PG16/v1.6.0-rc0
ARG PGVECTOR_VERSION=0.8.7

RUN apt-get update \
 && apt-get install -y --no-install-recommends \
      build-essential \
      postgresql-server-dev-16 \
      flex \
      bison \
      curl \
      ca-certificates \
 && rm -rf /var/lib/apt/lists/*

# pgvector: built from source so the extension always matches the server's
# major version instead of depending on the apt packaging timeline.
RUN set -eux; \
    mkdir -p /tmp/pgvector; \
    curl -fsSL "https://github.com/pgvector/pgvector/archive/refs/tags/v${PGVECTOR_VERSION}.tar.gz" \
      | tar -xz -C /tmp/pgvector --strip-components=1; \
    make -C /tmp/pgvector -j"$(nproc)"; \
    make -C /tmp/pgvector install; \
    rm -rf /tmp/pgvector

# Apache AGE: provides the openCypher graph engine inside the same server.
RUN set -eux; \
    mkdir -p /tmp/age; \
    curl -fsSL "https://github.com/apache/age/archive/refs/tags/PG16%2Fv1.6.0-rc0.tar.gz" \
      | tar -xz -C /tmp/age --strip-components=1; \
    make -C /tmp/age -j"$(nproc)"; \
    make -C /tmp/age install; \
    rm -rf /tmp/age

# Extensions are created by ontology/store/postgres/schema.sql, not here: the
# migration is the single place that knows what the schema requires.
