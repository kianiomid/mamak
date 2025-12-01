## Mamak Service
- A small backend service for an app where moms can do short practice sessions with their kids.

## Technical Details
- Language: Golang
- API Interface: Rest
- Storage: In Memory

## Requirements
- Go: >= v1.24

## How to RUN
### 1- Running the Application Manually
```
cd src/
cp .env.example /cmd/.env
go mod tidy
go run cmd/main.go
```

### 2- Running the Application with Docker:
```
docker compose -f .deploy/docker-compose.yml up -d --build
```


