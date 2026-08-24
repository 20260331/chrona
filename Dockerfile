FROM golang:1.26.2-alpine AS build
WORKDIR /src
COPY go.mod go.sum* ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/chronad ./cmd/chronad && \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/chrona-worker ./cmd/chrona-worker && \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/chronactl ./cmd/chronactl

FROM alpine:3.22
RUN addgroup -S chrona && adduser -S -G chrona chrona
WORKDIR /app
COPY --from=build /out/chronad /out/chrona-worker /out/chronactl /usr/local/bin/
COPY migrations /app/migrations
COPY web /app/web
USER chrona
EXPOSE 8080 9090
ENTRYPOINT ["chronad"]
CMD ["serve"]
