FROM golang:1.26-bookworm AS build
WORKDIR /src
COPY go.work ./
COPY ontology/ ./ontology/
COPY . ./
COPY model_packs/ ./model_packs/
RUN CGO_ENABLED=0 go build -trimpath -o /out/cognitive-server ./cmd/cognitive

FROM python:3.11-slim-bookworm
WORKDIR /app
COPY --from=build /out/cognitive-server /usr/local/bin/cognitive-server
COPY document/50-model-packs/ /app/model_packs/
COPY skill_packs/ ./skill_packs/
COPY operator_packs/ ./operator_packs/
COPY config.example.yaml ./config.yaml
COPY doc-providers/schema-extractor/ /app/doc-providers/schema-extractor/
RUN mkdir -p /data && chown -R 10001:10001 /app /data
USER 10001:10001
EXPOSE 9902
ENTRYPOINT ["cognitive-server"]
CMD ["--store=sqlite", "--sqlite-dsn=file:/data/cognitive.sqlite?_pragma=foreign_keys(1)&_pragma=busy_timeout(5000)"]
