# Changelog API

A simple CRUD REST API for managing changelog posts built with Go, Chi router, and PostgreSQL.

## Features

- Create, Read, Update, Delete changelog posts
- HTML description support
- Multiple images per changelog (stored as JSONB)
- Track which users have seen each changelog
- Pagination support
- RESTful API design
- PostgreSQL database with proper indexing
- Docker support for easy development

## Tech Stack

- **Language**: Go 1.21+
- **Router**: Chi v5
- **Database**: PostgreSQL 16
- **Container**: Docker & Docker Compose

## Project Structure

```
.
├── cmd/
│   └── api/
│       └── main.go              # Application entry point
├── internal/
│   ├── handlers/
│   │   └── handlers.go          # HTTP request handlers
│   ├── models/
│   │   └── changelog.go         # Data models
│   └── repository/
│       └── repository.go        # Database operations
├── migrations/
│   ├── 001_initial_schema.sql   # Database schema
│   └── down.sql                 # Rollback migrations
├── docker-compose.yml           # Docker setup
├── Makefile                     # Build commands
└── README.md
```

## Getting Started

### Prerequisites

- Go 1.21 or higher
- Docker and Docker Compose
- Make (optional, for convenience commands)

### Installation

1. Clone the repository:
```bash
git clone https://github.com/FlowieAI/changelog.git
cd changelog
```

2. Copy environment variables:
```bash
cp .env.example .env
```

3. Install dependencies:
```bash
go mod download
```

### Running the Application

#### Option 1: Using Make (recommended)

Start the database:
```bash
make docker-up
```

Run migrations:
```bash
make migrate-up
```

Run the application:
```bash
make run
```

Or start everything at once:
```bash
make dev
```

#### Option 2: Manual Setup

Start PostgreSQL:
```bash
docker-compose up -d
```

Wait for database to be ready, then run migrations:
```bash
docker exec -i changelog_db psql -U changelog -d changelog < migrations/001_initial_schema.sql
```

Run the application:
```bash
go run cmd/api/main.go
```

The API will be available at `http://localhost:8080`

## API Endpoints

### Health Check
```
GET /health
```

### Changelogs

#### Create a changelog
```
POST /api/v1/changelogs
Content-Type: application/json

{
  "title": "Version 1.0.0 Released",
  "description": "<h1>New Features</h1><p>Exciting updates!</p>",
  "images": ["https://example.com/image1.jpg", "https://example.com/image2.jpg"]
}
```

#### Get all changelogs (with pagination)
```
GET /api/v1/changelogs?limit=10&offset=0
```

Response:
```json
{
  "data": [...],
  "total": 100,
  "limit": 10,
  "offset": 0,
  "total_pages": 10
}
```

#### Get a specific changelog
```
GET /api/v1/changelogs/{id}
```

#### Update a changelog
```
PUT /api/v1/changelogs/{id}
Content-Type: application/json

{
  "title": "Updated Title",
  "description": "<p>Updated description</p>",
  "images": ["https://example.com/new-image.jpg"]
}
```

Note: All fields are optional in the update request.

#### Delete a changelog
```
DELETE /api/v1/changelogs/{id}
```

#### Mark changelog as seen
```
POST /api/v1/changelogs/{id}/seen
Content-Type: application/json

{
  "user_uuid": "123e4567-e89b-12d3-a456-426614174000"
}
```

#### Get users who've seen a changelog
```
GET /api/v1/changelogs/{id}/seen
```

Response:
```json
[
  {
    "changelog_id": "123e4567-e89b-12d3-a456-426614174000",
    "user_uuid": "456e7890-e89b-12d3-a456-426614174111",
    "seen_at": "2024-01-15T10:30:00Z"
  }
]
```

## Database Schema

### changelogs table
- `id` (UUID, primary key)
- `title` (VARCHAR 255)
- `description` (TEXT) - HTML content
- `images` (JSONB) - Array of image URLs
- `created_at` (TIMESTAMP)
- `updated_at` (TIMESTAMP)

### changelog_seen table
- `changelog_id` (UUID, foreign key)
- `user_uuid` (UUID)
- `seen_at` (TIMESTAMP)
- Primary key: `(changelog_id, user_uuid)`

## Development

### Build the application
```bash
make build
```

### Run tests
```bash
make test
```

### View Docker logs
```bash
make docker-logs
```

### Stop Docker containers
```bash
make docker-down
```

### Reset database
```bash
make migrate-down
make migrate-up
```

## Environment Variables

- `DATABASE_URL` - PostgreSQL connection string (default: `postgres://changelog:changelog@localhost:5432/changelog?sslmode=disable`)
- `PORT` - Server port (default: `8080`)

## Kubernetes Deployment

This service is designed to be deployed on Kubernetes using the manifests in the `k8s/` directory.

### Prerequisites

- Kubernetes cluster (configured via https://github.com/FlowieAI/k8s-deployments)
- PostgreSQL database (running in the cluster or external)
- kubectl configured to access your cluster

### Deployment Steps

1. **Update the secret with your database connection string:**

Edit `k8s/secret.yaml` and replace the `database-url` with your PostgreSQL connection string:
```yaml
database-url: "postgres://username:password@postgres-host:5432/changelog?sslmode=require"
```

2. **Update the ingress with your domain:**

Edit `k8s/ingress.yaml` and replace `changelog.yourdomain.com` with your actual domain.

3. **Apply the Kubernetes manifests:**

```bash
# Apply secret (do this first)
kubectl apply -f k8s/secret.yaml

# Run database migration
kubectl apply -f k8s/migration-job.yaml

# Wait for migration to complete
kubectl wait --for=condition=complete job/changelog-migration --timeout=300s

# Deploy the application
kubectl apply -f k8s/deployment.yaml
kubectl apply -f k8s/service.yaml
kubectl apply -f k8s/ingress.yaml
```

4. **Verify deployment:**

```bash
# Check if pods are running
kubectl get pods -l app=changelog-api

# Check service
kubectl get svc changelog-api

# Check ingress
kubectl get ingress changelog-api

# View logs
kubectl logs -l app=changelog-api --tail=50 -f
```

### Continuous Deployment

The repository includes a GitHub Actions workflow (`.github/workflows/docker-build.yml`) that automatically:
- Builds the Docker image on every push to `main`
- Pushes the image to GitHub Container Registry (ghcr.io)
- Tags images with branch name, commit SHA, and `latest`

The image will be available at: `ghcr.io/flowieai/changelog:latest`

### Adding to k8s-deployments Repository

To integrate this service into your k8s-deployments repository:

1. Copy the `k8s/` directory contents to your k8s-deployments repo:
```bash
cp -r k8s/ ../k8s-deployments/services/changelog/
```

2. Update your ArgoCD or Flux configuration to include the changelog service.

3. Ensure your PostgreSQL database is accessible from the cluster.

### Environment Variables (Kubernetes)

The application uses the following environment variables in Kubernetes:
- `DATABASE_URL` - Set via Secret (`changelog-secrets`)
- `PORT` - Set to `8080` in the deployment

### Scaling

To scale the number of replicas:
```bash
kubectl scale deployment changelog-api --replicas=3
```

Or update the `replicas` field in `k8s/deployment.yaml`.

### Database Migration

The migration job (`k8s/migration-job.yaml`) should be run:
- Before the first deployment
- After any database schema changes

To manually run migrations:
```bash
kubectl delete job changelog-migration  # Delete old job if exists
kubectl apply -f k8s/migration-job.yaml
kubectl logs -f job/changelog-migration
```

### Monitoring

The deployment includes:
- **Liveness probe**: Checks `/health` endpoint every 10s
- **Readiness probe**: Checks `/health` endpoint every 5s
- **Resource limits**: 256Mi memory, 500m CPU

### Troubleshooting

Check pod logs:
```bash
kubectl logs -l app=changelog-api --tail=100
```

Describe pod for events:
```bash
kubectl describe pod -l app=changelog-api
```

Test database connectivity:
```bash
kubectl run psql-test --rm -it --image=postgres:16-alpine -- psql $DATABASE_URL
```

## Contributing

1. Fork the repository
2. Create a feature branch
3. Commit your changes
4. Push to the branch
5. Create a Pull Request

## License

MIT License
