# Evaluation image: retain the Go toolchain so the project can be edited,
# compiled, and tested inside an isolated container.
FROM golang:1.26.5-bookworm

ENV GOTOOLCHAIN=local

WORKDIR /app

# Chrona currently uses only the Go standard library, so no go.sum or module
# download layer is needed. Copy the complete source for offline evaluation.
COPY go.mod ./
COPY . .

# Validate every package while retaining source and compiler in the final image.
RUN go build ./...

CMD ["bash"]
