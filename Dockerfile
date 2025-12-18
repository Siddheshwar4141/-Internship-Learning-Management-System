FROM golang:1.22-alpine
WORKDIR /app
COPY . .
RUN go mod init go-user-age-api && go mod tidy
CMD ["go","run","cmd/server/main.go"]