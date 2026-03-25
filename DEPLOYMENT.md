# Deployment Guide for k8s-deployments

This guide explains how to deploy the changelog service to your Kubernetes cluster managed by https://github.com/FlowieAI/k8s-deployments.

## Quick Start

### 1. Copy Manifests to k8s-deployments Repository

```bash
# Clone or navigate to your k8s-deployments repository
cd ../k8s-deployments

# Create directory for changelog service
mkdir -p services/changelog

# Copy Kubernetes manifests
cp ../changelog/k8s/* services/changelog/
```

### 2. Update Configuration

**Update Secret (`services/changelog/secret.yaml`):**
```yaml
stringData:
  database-url: "postgres://user:pass@your-postgres-host:5432/changelog?sslmode=require"
```

**Update Ingress (`services/changelog/ingress.yaml`):**
```yaml
spec:
  tls:
  - hosts:
    - changelog.flowieai.com  # Your actual domain
    secretName: changelog-tls
  rules:
  - host: changelog.flowieai.com  # Your actual domain
```

### 3. Deploy to Kubernetes

```bash
# From k8s-deployments repository
cd services/changelog

# Apply configurations
kubectl apply -f secret.yaml
kubectl apply -f migration-job.yaml

# Wait for migration to complete
kubectl wait --for=condition=complete job/changelog-migration --timeout=300s

# Deploy the service
kubectl apply -f deployment.yaml
kubectl apply -f service.yaml
kubectl apply -f ingress.yaml
```

### 4. Verify Deployment

```bash
# Check pods are running
kubectl get pods -l app=changelog-api

# Check service
kubectl get svc changelog-api

# View logs
kubectl logs -l app=changelog-api --tail=50 -f

# Test health endpoint (if you have port-forward)
kubectl port-forward svc/changelog-api 8080:80
curl http://localhost:8080/health
```

## CI/CD Pipeline

The repository includes GitHub Actions workflow for automated builds:

1. **Push to main** triggers Docker image build
2. Image is pushed to `ghcr.io/flowieai/changelog:latest`
3. Update your k8s-deployments to pull the latest image

### Manual Image Update

If using GitOps (ArgoCD/Flux), update the image tag in `deployment.yaml`:
```yaml
containers:
- name: changelog-api
  image: ghcr.io/flowieai/changelog:v1.0.0  # Specific version
```

Or use `latest` for automatic updates:
```yaml
image: ghcr.io/flowieai/changelog:latest
imagePullPolicy: Always
```

## Database Setup

### Option 1: Existing PostgreSQL in Cluster

Update the secret with your existing PostgreSQL connection string:
```yaml
database-url: "postgres://user:pass@postgres-service.default.svc.cluster.local:5432/changelog"
```

### Option 2: External PostgreSQL (Managed Database)

Use a managed PostgreSQL service (AWS RDS, GCP Cloud SQL, etc.):
```yaml
database-url: "postgres://user:pass@your-db.region.provider.com:5432/changelog?sslmode=require"
```

### Option 3: Deploy PostgreSQL in Kubernetes

Create `services/changelog/postgres.yaml`:
```yaml
apiVersion: apps/v1
kind: StatefulSet
metadata:
  name: changelog-postgres
spec:
  serviceName: postgres-service
  replicas: 1
  selector:
    matchLabels:
      app: changelog-postgres
  template:
    metadata:
      labels:
        app: changelog-postgres
    spec:
      containers:
      - name: postgres
        image: postgres:16-alpine
        env:
        - name: POSTGRES_DB
          value: changelog
        - name: POSTGRES_USER
          value: changelog
        - name: POSTGRES_PASSWORD
          valueFrom:
            secretKeyRef:
              name: postgres-secret
              key: password
        ports:
        - containerPort: 5432
        volumeMounts:
        - name: postgres-data
          mountPath: /var/lib/postgresql/data
  volumeClaimTemplates:
  - metadata:
      name: postgres-data
    spec:
      accessModes: ["ReadWriteOnce"]
      resources:
        requests:
          storage: 10Gi
---
apiVersion: v1
kind: Service
metadata:
  name: postgres-service
spec:
  selector:
    app: changelog-postgres
  ports:
  - port: 5432
    targetPort: 5432
```

## Migrations

### Running Migrations

Migrations run automatically via Kubernetes Job on first deployment.

### Manual Migration

```bash
# Delete existing job
kubectl delete job changelog-migration

# Apply migration job
kubectl apply -f migration-job.yaml

# Watch migration logs
kubectl logs -f job/changelog-migration
```

### Rollback Migration

```bash
# Create rollback job
kubectl create job changelog-rollback --from=cronjob/changelog-migration \
  --image=postgres:16-alpine \
  -- /bin/sh -c "psql \$DATABASE_URL < /migrations/down.sql"
```

## Scaling

### Horizontal Scaling

```bash
# Scale to 3 replicas
kubectl scale deployment changelog-api --replicas=3

# Or use HPA (Horizontal Pod Autoscaler)
kubectl autoscale deployment changelog-api --cpu-percent=70 --min=2 --max=10
```

### Vertical Scaling

Update resources in `deployment.yaml`:
```yaml
resources:
  requests:
    memory: "128Mi"
    cpu: "200m"
  limits:
    memory: "512Mi"
    cpu: "1000m"
```

## Monitoring & Observability

### Health Checks

The service exposes a health endpoint at `/health`:
```bash
curl https://changelog.flowieai.com/health
```

### Logging

View application logs:
```bash
# Real-time logs
kubectl logs -l app=changelog-api -f

# Last 100 lines
kubectl logs -l app=changelog-api --tail=100

# Logs from specific pod
kubectl logs changelog-api-xxxxx-xxxxx
```

### Metrics (Optional)

To add Prometheus metrics, update the code to expose `/metrics` endpoint and add annotations to the deployment:
```yaml
metadata:
  annotations:
    prometheus.io/scrape: "true"
    prometheus.io/port: "8080"
    prometheus.io/path: "/metrics"
```

## Security Best Practices

1. **Use Secrets for Sensitive Data:**
   - Store database credentials in Kubernetes Secrets
   - Never commit secrets to git
   - Use tools like Sealed Secrets or External Secrets Operator

2. **Enable TLS:**
   - Use cert-manager for automatic certificate management
   - Configure ingress with proper TLS settings

3. **Network Policies:**
   - Restrict traffic between pods
   - Only allow necessary connections

4. **Resource Limits:**
   - Set appropriate CPU/memory limits
   - Prevent resource exhaustion

5. **Image Security:**
   - Use specific image tags (not `latest` in production)
   - Scan images for vulnerabilities
   - Use minimal base images (alpine)

## Troubleshooting

### Pod Not Starting

```bash
# Check pod events
kubectl describe pod -l app=changelog-api

# Check logs
kubectl logs -l app=changelog-api
```

### Database Connection Issues

```bash
# Test database connectivity
kubectl run psql-test --rm -it --image=postgres:16-alpine \
  --env="DATABASE_URL=postgres://..." \
  -- psql $DATABASE_URL -c "SELECT 1"
```

### Service Not Accessible

```bash
# Check service endpoints
kubectl get endpoints changelog-api

# Check ingress
kubectl describe ingress changelog-api

# Port forward for testing
kubectl port-forward svc/changelog-api 8080:80
curl http://localhost:8080/health
```

### High Memory Usage

```bash
# Check resource usage
kubectl top pods -l app=changelog-api

# Increase memory limits if needed
```

## Rollback

### Rollback Deployment

```bash
# View rollout history
kubectl rollout history deployment/changelog-api

# Rollback to previous version
kubectl rollout undo deployment/changelog-api

# Rollback to specific revision
kubectl rollout undo deployment/changelog-api --to-revision=2
```

## Cleanup

```bash
# Delete all changelog resources
kubectl delete -f services/changelog/

# Or individually
kubectl delete deployment changelog-api
kubectl delete service changelog-api
kubectl delete ingress changelog-api
kubectl delete secret changelog-secrets
kubectl delete job changelog-migration
```

## Support

For issues related to:
- **Application code**: https://github.com/FlowieAI/changelog/issues
- **Kubernetes deployment**: https://github.com/FlowieAI/k8s-deployments/issues
