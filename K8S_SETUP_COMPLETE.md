# Kubernetes Deployment Setup - Complete

The changelog service has been successfully configured for deployment to k8s-deployments!

## What Was Done

### 1. Manifests Copied to k8s-deployments
Location: `/Users/nicolas/Apps/k8s-deployments/services/changelog/`

Files copied:
- `deployment.yaml` - Main application deployment
- `service.yaml` - ClusterIP service
- `secret.yaml` - Database credentials (template)
- `migration-job.yaml` - Database migration job
- `ingress.yaml` - Ingress configuration (optional)

### 2. Helm Values Created for Demo Environment
Location: `/Users/nicolas/Apps/k8s-deployments/releases/demo/values/changelog/`

Files created:
- `values.yaml` - Static configuration (replicas, image, health checks)
- `values.yaml.gotmpl` - Environment-specific templated values (database, URLs, resources)

**Configuration Pattern:**
```yaml
envVars:
  SERVICE_BASE_URL: "{{ .Values.demo.backendUrl }}"
  POSTGRES_HOST: "{{ .Values.gcp.cloudSql.identityDatabaseIp }}"
  DATABASE_URL: "postgres://changelog:PASSWORD@{{ .Values.gcp.cloudSql.identityDatabaseIp }}:5432/changelog?sslmode=require"
```

### 3. Added to Demo Helmfile
Location: `/Users/nicolas/Apps/k8s-deployments/releases/demo/helmfile.yaml`

Added release:
```yaml
- name: changelog
  version: 0.1.0
  namespace: default
  chart: flowie/changelog
  inherit:
    - template: default
```

## Next Steps

### 1. Configure Database Credentials

**Option A: Use existing database**
Edit the database password in:
`/Users/nicolas/Apps/k8s-deployments/releases/demo/values/changelog/values.yaml.gotmpl`

Change line 18:
```yaml
POSTGRES_PASSWORD: "YOUR_SECURE_PASSWORD_HERE"
```

**Option B: Add dedicated changelog database**
Edit `/Users/nicolas/Apps/k8s-deployments/environments/demo.yaml` and add:
```yaml
cloudSql:
  changelogDatabaseIp: "10.1.0.X"  # Your Cloud SQL IP
```

Then update `values.yaml.gotmpl` to use:
```yaml
POSTGRES_HOST: "{{ .Values.gcp.cloudSql.changelogDatabaseIp }}"
```

### 2. Create Helm Chart Package

The changelog service needs to be packaged as a Helm chart and pushed to the artifact registry:

```bash
cd /Users/nicolas/Apps/changelog

# Create Helm chart structure
mkdir -p helm-chart/changelog/templates

# Copy templates
cp k8s/deployment.yaml helm-chart/changelog/templates/
cp k8s/service.yaml helm-chart/changelog/templates/

# Create Chart.yaml
cat > helm-chart/changelog/Chart.yaml <<EOF
apiVersion: v2
name: changelog
description: Changelog API service
type: application
version: 0.1.0
appVersion: "latest"
EOF

# Package the chart
helm package helm-chart/changelog

# Push to artifact registry
helm push changelog-0.1.0.tgz oci://europe-west2-docker.pkg.dev/flowie-infra/helm
```

### 3. Deploy to Demo Environment

```bash
cd /Users/nicolas/Apps/k8s-deployments/releases/demo

# Preview changes
helmfile diff --selector name=changelog

# Apply deployment
helmfile apply --selector name=changelog
```

### 4. Run Database Migration

After the first deployment:
```bash
kubectl apply -f /Users/nicolas/Apps/k8s-deployments/services/changelog/migration-job.yaml
kubectl logs -f job/changelog-migration
```

### 5. Verify Deployment

```bash
# Check pods
kubectl get pods -l app=changelog-api

# Check service
kubectl get svc changelog-api

# View logs
kubectl logs -l app=changelog-api -f

# Test health endpoint
kubectl port-forward svc/changelog-api 8080:80
curl http://localhost:8080/health
```

## For Staging & Production

Repeat the same structure for staging and production:

```bash
# Staging
mkdir -p /Users/nicolas/Apps/k8s-deployments/releases/staging/values/changelog
cp /Users/nicolas/Apps/k8s-deployments/releases/demo/values/changelog/* \
   /Users/nicolas/Apps/k8s-deployments/releases/staging/values/changelog/

# Production
mkdir -p /Users/nicolas/Apps/k8s-deployments/releases/production/values/changelog
cp /Users/nicolas/Apps/k8s-deployments/releases/demo/values/changelog/* \
   /Users/nicolas/Apps/k8s-deployments/releases/production/values/changelog/
```

Then:
1. Update database credentials for each environment
2. Add changelog release to `releases/staging/helmfile.yaml`
3. Add changelog release to `releases/production/helmfile.yaml`

## CI/CD Pipeline

The GitHub Actions workflow will automatically:
1. Build Docker image on push to main
2. Push to `ghcr.io/flowieai/changelog:latest`
3. Tag with version, branch, and SHA

To trigger deployment after new image is built:
```bash
# Update version in helmfile
cd /Users/nicolas/Apps/k8s-deployments
./versions.sh set demo changelog 0.1.1
```

## Database Configuration Summary

**Current Setup (Demo):**
- Uses existing `identityDatabaseIp: 10.1.0.8`
- Database: `changelog`
- User: `changelog`
- Password: **NEEDS TO BE SET**

**Database Schema:**
- `changelogs` table - stores changelog posts
- `changelog_seen` table - tracks user views
- Automatic migration via Kubernetes Job

## Important Notes

1. **Helm Chart Required**: You must create and push a Helm chart to the artifact registry before deploying
2. **Database Password**: Update the password in values.yaml.gotmpl before deploying
3. **Testing**: Test in demo environment before promoting to staging/production
4. **Version Management**: Use `versions.sh` script for version updates
5. **No Ingress Yet**: The service uses ClusterIP, add ingress configuration if external access is needed

## Configuration Files Reference

### Key Files in k8s-deployments:
```
k8s-deployments/
├── services/changelog/          # Raw K8s manifests (reference)
├── releases/demo/
│   ├── helmfile.yaml           # Added changelog release
│   └── values/changelog/       # Helm values
│       ├── values.yaml         # Static config
│       └── values.yaml.gotmpl  # Templated config
└── environments/demo.yaml      # Environment variables
```

### Key Files in changelog repo:
```
changelog/
├── Dockerfile                  # Multi-stage build
├── .github/workflows/
│   └── docker-build.yml       # CI/CD pipeline
├── k8s/                       # K8s manifests
├── migrations/                # SQL migrations
└── DEPLOYMENT.md             # Full deployment guide
```

## Quick Commands Reference

```bash
# Deploy changelog to demo
cd /Users/nicolas/Apps/k8s-deployments/releases/demo
helmfile apply --selector name=changelog

# View logs
kubectl logs -l app=changelog-api -f

# Run migration
kubectl apply -f ../../services/changelog/migration-job.yaml

# Check deployment status
kubectl get all -l app=changelog-api

# Update version
cd /Users/nicolas/Apps/k8s-deployments
./versions.sh set demo changelog 0.1.1
```

## Support

- Changelog repo: https://github.com/FlowieAI/changelog
- k8s-deployments repo: https://github.com/FlowieAI/k8s-deployments
- See DEPLOYMENT.md in changelog repo for detailed deployment guide
