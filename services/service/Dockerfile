FROM golang:1.25.0-alpine AS build
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod tidy && go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o ./bin/app ./cmd/main.go

FROM golang:1.25.0-alpine AS production
WORKDIR /app
COPY --from=build /app/bin/app ./bin
COPY ./migrations ./migrations
ENTRYPOINT ["/app/bin"]