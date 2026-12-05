FROM golang:1.27-alpine AS builder
WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/flashport-mcp ./cmd/flashport-mcp

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /out/flashport-mcp /usr/local/bin/flashport-mcp
WORKDIR /workspace
ENV XDG_DATA_HOME=/data HOME=/data
CMD ["flashport-mcp"]