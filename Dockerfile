FROM golang:1.25.12-alpine AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd ./cmd
RUN CGO_ENABLED=0 go build -trimpath -o /out/catalog ./cmd/catalog

FROM build AS test
RUN test -z "$(gofmt -l ./cmd)" && go vet ./... && go test ./...

FROM alpine:3.23
COPY --from=build /out/catalog /usr/local/bin/catalog
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/catalog"]
