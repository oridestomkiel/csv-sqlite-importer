# Multi-stage build para Go
FROM golang:1.21-alpine AS builder

# Instalar dependências de build
RUN apk add --no-cache gcc musl-dev sqlite-dev

WORKDIR /app

# Copiar arquivos Go
COPY go.mod go.sum* ./
RUN go mod download

# Copiar código fonte
COPY . .

# Build
RUN CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -o csv-importer ./cmd/csv-importer

# Stage de produção
FROM alpine:latest

RUN apk --no-cache add ca-certificates sqlite-libs

WORKDIR /root/

# Copiar binário
COPY --from=builder /app/csv-importer .

# Criar volume para dados
VOLUME ["/data"]

# Criar usuário não-root
RUN addgroup -g 1001 -S appuser && \
    adduser -S appuser -u 1001 -G appuser

USER appuser

ENTRYPOINT ["./csv-importer"]

# Exemplo de uso:
# docker run -v $(pwd)/data:/data csv-sqlite-importer import /data/file.csv --table users --database /data/app.db
