# Etapa de compilación (Builder)
FROM golang:1.26-alpine AS builder

# Instalar certificados y git
RUN apk add --no-cache git ca-certificates

WORKDIR /app

# Configurar GOPROXY con fallback directo para evitar timeouts en servidores VPS
ENV GOPROXY=https://proxy.golang.org,direct

# Copiar archivos de dependencias primero para aprovechar el cache de Docker
COPY go.mod go.sum ./
RUN go mod download || go mod download

# Copiar el resto del código fuente
COPY . .

# Compilar el binario optimizado para producción
# CGO_ENABLED=0 asegura que el binario sea estático y funcione en alpine
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-w -s" -o /huellitas-api ./cmd/api/main.go

# Etapa de ejecución (Runtime)
FROM alpine:latest

RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

# Copiar el binario desde el builder
COPY --from=builder /huellitas-api .

# Copiar credenciales de Firebase y otros assets necesarios para producción
COPY --from=builder /app/firebase-service-account.json .

# Exponer el puerto por defecto
EXPOSE 8080

# Ejecutar la aplicación
CMD ["./huellitas-api"]
