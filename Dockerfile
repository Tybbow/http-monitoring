# Une seule recette, deux images : `--target api` et `--target checker`.
FROM golang:1.26-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ENV CGO_ENABLED=0
RUN go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api \
 && go build -trimpath -ldflags="-s -w" -o /out/checker ./cmd/checker

# distroless/static : certificats CA (HTTPS) + fuseaux horaires, sans shell, utilisateur non-root.
FROM gcr.io/distroless/static-debian12:nonroot AS api
COPY --from=build /out/api /api
EXPOSE 8080
ENTRYPOINT ["/api"]

FROM gcr.io/distroless/static-debian12:nonroot AS checker
COPY --from=build /out/checker /checker
ENTRYPOINT ["/checker"]
