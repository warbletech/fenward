FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o fenward . \
 && ln -s fenward heron-ops

FROM gcr.io/distroless/static:nonroot
COPY --from=builder /app/fenward /fenward
# Legacy name kept for one release after the rename from Heron Ops.
COPY --from=builder /app/heron-ops /heron-ops
USER nonroot:nonroot
ENTRYPOINT ["/fenward"]
