FROM golang:1.22-bookworm AS build

WORKDIR /workdir

# Download dependencies in their own layer, so that it is cached between
# builds that only change the source.
COPY go.* ./
RUN go mod download

COPY *.go ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o dummy-consumer .

FROM gcr.io/distroless/static-debian12:nonroot AS production

COPY --from=build /workdir/dummy-consumer /

CMD ["/dummy-consumer"]
