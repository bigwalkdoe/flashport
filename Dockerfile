FROM golang:1.27-alpine AS builder
WORKDIR /app
COPY . .
RUN CGO_ENABLED=0 go build -trimpath -o /out/flashport ./cmd/flashport

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=builder /out/flashport /usr/local/bin/flashport
WORKDIR /workspace
ENV XDG_DATA_HOME=/data HOME=/data
CMD ["flashport"]