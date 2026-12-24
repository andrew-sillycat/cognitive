FROM rust:1.90-bookworm AS graph
ARG TARGETARCH
COPY ontology/scripts/cypherlite/ /bridge/
RUN git init /cypherlite && \
    git -C /cypherlite fetch --depth 1 https://github.com/Epsilondelta-ai/CypherLite.git "$(sed -n 's/^rev=//p' /bridge/build.sh)" && \
    bash /bridge/build.sh /cypherlite /native "linux_${TARGETARCH}"

FROM golang:1.26-bookworm AS build
WORKDIR /src
COPY . ./
COPY --from=graph /native/ ./ontology/store/cypherlite/native/
RUN CGO_ENABLED=1 go build -trimpath -o /out/cognitive-server ./cmd/cognitive

FROM python:3.11-slim-bookworm
WORKDIR /app
COPY --from=build /out/cognitive-server /usr/local/bin/cognitive-server
COPY skill_packs/ ./skill_packs/
COPY operator_packs/ ./operator_packs/
COPY config.example.yaml ./config.yaml
COPY doc-providers/schema-extractor/ /app/doc-providers/schema-extractor/
RUN mkdir -p /data && chown -R 10001:10001 /app /data
USER 10001:10001
EXPOSE 9902
ENTRYPOINT ["cognitive-server"]
CMD ["--model-pack=/app/model_packs/ontology.yaml"]
