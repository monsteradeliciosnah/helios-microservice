FROM golang:1.22 as build
WORKDIR /app
COPY . .
RUN go mod download && CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /helios ./cmd/server

FROM gcr.io/distroless/base-debian12
WORKDIR /
COPY --from=build /helios /helios
EXPOSE 8080
USER 65532:65532
ENTRYPOINT ["/helios"]
