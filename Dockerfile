FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /slash-pages ./cmd/slash-pages

FROM gcr.io/distroless/static-debian13:nonroot
# Links the package to the repository. deploy/poll.sh also uses it to find old images.
LABEL org.opencontainers.image.source=https://github.com/ss49919201/slash-pages
COPY --from=build /slash-pages /slash-pages
ENTRYPOINT ["/slash-pages"]
