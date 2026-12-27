FROM golang:1.26-alpine AS builder

WORKDIR /workspace/GoProjectStructure
COPY --from=gox go.mod /workspace/Library/go.mod
COPY --from=gox envx /workspace/Library/envx
COPY --from=gox authx /workspace/Library/authx
COPY --from=gox validx /workspace/Library/validx
COPY --from=gox dbx /workspace/Library/dbx
COPY --from=gox httpx /workspace/Library/httpx
COPY --from=gox mwx /workspace/Library/mwx
COPY --from=gox obsx /workspace/Library/obsx
COPY --from=gox docx /workspace/Library/docx
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN mkdir -p /out
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api .
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate

FROM alpine:3.22

RUN apk add --no-cache ca-certificates && addgroup -S app && adduser -S app -G app
WORKDIR /app
COPY --from=builder /out/api /app/api
COPY --from=builder /out/migrate /app/migrate
COPY --from=builder /workspace/GoProjectStructure/migrations /app/migrations
USER app

EXPOSE 8080
ENTRYPOINT ["/app/api"]
