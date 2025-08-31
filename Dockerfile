# syntax=docker/dockerfile:1
FROM golang:1.22 as build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 \
go build -ldflags "-s -w -X github.com/teambee/player-sv/internal/version.Version=${VERSION} -X github.com/teambee/player-sv/internal/version.Commit=${COMMIT}" \
-o /out/app ./cmd/app

FROM gcr.io/distroless/base-debian12
WORKDIR /
COPY --from=build /out/app /app
ENV ENV=prod HTTP_ADDR=":8080" METRICS_ADDR=":9090"
EXPOSE 8080 9090
USER 65532:65532
ENTRYPOINT ["/app"]