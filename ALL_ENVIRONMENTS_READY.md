# All Environments Ready - Changelog Service

All environments (Demo, Staging, and Production) are now configured and ready for the changelog service deployment!

## Summary

✅ **Demo Environment** - Ready
✅ **Staging Environment** - Ready
✅ **Production Environment** - Ready

## Configuration Overview

### Demo Environment
- **Cluster:** `gke_flowie-demo_europe-west9_flowie-autopilot-private-cluster`
- **Database IP:** `10.1.0.8` (identityDatabaseIp)
- **Replicas:** 2
- **Resources:** 100m CPU / 128Mi RAM (requests), 500m CPU / 512Mi RAM (limits)
- **Backend URL:** `https://back.demo.flowieapp.com`

### Staging Environment
- **Cluster:** `gke_flowie-stg_europe-west9_flowie-autopilot-private-cluster`
- **Database IP:** `10.9.80.5` (identityDatabaseIp)
- **Replicas:** 2
- **Resources:** 100m CPU / 128Mi RAM (requests), 500m CPU / 512Mi RAM (limits)
- **Auth0:** `https://flowie-staging.eu.auth0.com/`

### Production Environment
- **Cluster:** `gke_flowie-app-367611_europe-west9_flowie-autopilot-private-cluster`
- **Database IP:** `10.23.48.5` (identityDatabaseIp)
- **Replicas:** 3 (higher for production)
- **Resources:** 200m CPU / 256Mi RAM (requests), 1000m CPU / 1Gi RAM (limits)
- **Auth0:** `https://flowie.eu.auth0.com/`

## Files Created

### k8s-deployments Repository Structure

```
k8s-deployments/
├── services/changelog/
│   ├── deployment.yaml
│   ├── service.yaml
│   ├── secret.yaml
│   ├── migration-job.yaml
│   └── ingress.yaml
│
├── releases/demo/
│   ├── helmfile.yaml (updated with changelog)
│   └── values/changelog/
│       ├── values.yaml
│       └── values.yaml.gotmpl
│
├── releases/staging/
│   ├── helmfile.yaml (updated with changelog)
│   └── values/changelog/
│       ├── values.yaml
│       └── values.yaml.gotmpl
│
└── releases/production/
    ├── helmfile.yaml (updated with changelog)
    └── values/changelog/
        ├── values.yaml
        └── values.yaml.gotmpl
```

## Before Deploying - Action Items

### 1. Set Database Passwords

**Demo:**
```bash
vim /Users/nicolas/Apps/k8s-deployments/releases/demo/values/changelog/values.yaml.gotmpl
# Update line: POSTGRES_PASSWORD: "CHANGE_ME_IN_PRODUCTION"
```

**Staging:**
```bash
vim /Users/nicolas/Apps/k8s-deployments/releases/staging/values/changelog/values.yaml.gotmpl
# Update line: POSTGRES_PASSWORD: "CHANGE_ME_STAGING"
```

**Production:**
```bash
vim /Users/nicolas/Apps/k8s-deployments/releases/production/values/changelog/values.yaml.gotmpl
# Update line: POSTGRES_PASSWORD: "CHANGE_ME_PRODUCTION"
```

### 2. Create Database in Cloud SQL

For each environment, create the `changelog` database and user:

```sql
-- Connect to Cloud SQL instance for each environment
CREATE DATABASE changelog;
CREATE USER changelog WITH PASSWORD 'YOUR_SECURE_PASSWORD';
GRANT ALL PRIVILEGES ON DATABASE changelog TO changelog;
```

**Database IPs:**
- Demo: `10.1.0.8`
- Staging: `10.9.80.5`
- Production: `10.23.48.5`

### 3. Create and Push Helm Chart

The changelog service needs to be packaged as a Helm chart:

```bash
cd /Users/nicolas/Apps/changelog

# Create Helm chart structure
mkdir -p helm-chart/changelog/templates

# Create Chart.yaml
cat > helm-chart/changelog/Chart.yaml <<'EOF'
apiVersion: v2
name: changelog
description: Changelog API service for FlowieAI
type: application
version: 0.1.0
appVersion: "latest"
maintainers:
  - name: FlowieAI Team
EOF

# Create values schema (optional but recommended)
cat > helm-chart/changelog/values.yaml <<'EOF'
replicaCount: 2

image:
  repository: ghcr.io/flowieai/changelog
  tag: latest
  pullPolicy: Always

service:
  type: ClusterIP
  port: 80
  targetPort: 8080

resources:
  requests:
    cpu: 100m
    memory: 128Mi
  limits:
    cpu: 500m
    memory: 512Mi

livenessProbe:
  httpGet:
    path: /health
    port: 8080
  initialDelaySeconds: 10
  periodSeconds: 10
  timeoutSeconds: 5
  failureThreshold: 3

readinessProbe:
  httpGet:
    path: /health
    port: 8080
  initialDelaySeconds: 5
  periodSeconds: 5
  timeoutSeconds: 3
  failureThreshold: 3

envVars: {}
EOF

# Convert K8s manifests to Helm templates
cat > helm-chart/changelog/templates/deployment.yaml <<'EOF'
apiVersion: apps/v1
kind: Deployment
metadata:
  name: {{ include "changelog.fullname" . }}
  labels:
    app: changelog-api
spec:
  replicas: {{ .Values.replicaCount }}
  selector:
    matchLabels:
      app: changelog-api
  template:
    metadata:
      labels:
        app: changelog-api
    spec:
      {{- if .Values.serviceAccount }}
      serviceAccountName: {{ include "changelog.fullname" . }}
      {{- end }}
      containers:
      - name: changelog-api
        image: "{{ .Values.image.repository }}:{{ .Values.image.tag }}"
        imagePullPolicy: {{ .Values.image.pullPolicy }}
        ports:
        - containerPort: {{ .Values.service.targetPort }}
          name: http
        env:
        {{- range $key, $value := .Values.envVars }}
        - name: {{ $key }}
          value: {{ $value | quote }}
        {{- end }}
        livenessProbe:
          {{- toYaml .Values.livenessProbe | nindent 10 }}
        readinessProbe:
          {{- toYaml .Values.readinessProbe | nindent 10 }}
        resources:
          {{- toYaml .Values.resources | nindent 10 }}
EOF

cat > helm-chart/changelog/templates/service.yaml <<'EOF'
apiVersion: v1
kind: Service
metadata:
  name: {{ include "changelog.fullname" . }}
  labels:
    app: changelog-api
spec:
  type: {{ .Values.service.type }}
  ports:
  - port: {{ .Values.service.port }}
    targetPort: {{ .Values.service.targetPort }}
    protocol: TCP
    name: http
  selector:
    app: changelog-api
EOF

cat > helm-chart/changelog/templates/_helpers.tpl <<'EOF'
{{- define "changelog.fullname" -}}
{{- default .Chart.Name .Values.nameOverride | trunc 63 | trimSuffix "-" -}}
{{- end -}}
EOF

{{- if .Values.serviceAccount }}
cat > helm-chart/changelog/templates/serviceaccount.yaml <<'EOF'
apiVersion: v1
kind: ServiceAccount
metadata:
  name: {{ include "changelog.fullname" . }}
  {{- if .Values.serviceAccount.annotations }}
  annotations:
    {{- toYaml .Values.serviceAccount.annotations | nindent 4 }}
  {{- end }}
EOF
{{- end }}

# Package the chart
helm package helm-chart/changelog

# Authenticate to Google Artifact Registry
gcloud auth configure-docker europe-west2-docker.pkg.dev

# Push to artifact registry
helm push changelog-0.1.0.tgz oci://europe-west2-docker.pkg.dev/flowie-infra/helm
```

## Deployment Instructions

### Deploy to Demo

```bash
cd /Users/nicolas/Apps/k8s-deployments/releases/demo

# Preview changes
helmfile diff --selector name=changelog

# Apply deployment
helmfile apply --selector name=changelog

# Run migration
kubectl --context gke_flowie-demo_europe-west9_flowie-autopilot-private-cluster \
  apply -f ../../services/changelog/migration-job.yaml

# Verify
kubectl --context gke_flowie-demo_europe-west9_flowie-autopilot-private-cluster \
  get pods -l app=changelog-api
```

### Deploy to Staging

```bash
cd /Users/nicolas/Apps/k8s-deployments/releases/staging

# Preview changes
helmfile diff --selector name=changelog

# Apply deployment
helmfile apply --selector name=changelog

# Run migration
kubectl --context gke_flowie-stg_europe-west9_flowie-autopilot-private-cluster \
  apply -f ../../services/changelog/migration-job.yaml

# Verify
kubectl --context gke_flowie-stg_europe-west9_flowie-autopilot-private-cluster \
  get pods -l app=changelog-api
```

### Deploy to Production

```bash
cd /Users/nicolas/Apps/k8s-deployments/releases/production

# Preview changes
helmfile diff --selector name=changelog

# Apply deployment
helmfile apply --selector name=changelog

# Run migration
kubectl --context gke_flowie-app-367611_europe-west9_flowie-autopilot-private-cluster \
  apply -f ../../services/changelog/migration-job.yaml

# Verify
kubectl --context gke_flowie-app-367611_europe-west9_flowie-autopilot-private-cluster \
  get pods -l app=changelog-api
```

## Version Management

Use the `versions.sh` script for managing versions across environments:

```bash
cd /Users/nicolas/Apps/k8s-deployments

# Compare versions between staging and production
./versions.sh compare changelog

# Set version for demo
./versions.sh set demo changelog 0.1.1

# Promote staging version to production
./versions.sh promote changelog
```

## CI/CD Pipeline

The GitHub Actions workflow will automatically:
1. Build Docker image on push to main
2. Push to `ghcr.io/flowieai/changelog:latest`
3. Tag with version, branch, and SHA

## Monitoring Commands

```bash
# View logs (Demo)
kubectl --context gke_flowie-demo_europe-west9_flowie-autopilot-private-cluster \
  logs -l app=changelog-api -f

# View logs (Staging)
kubectl --context gke_flowie-stg_europe-west9_flowie-autopilot-private-cluster \
  logs -l app=changelog-api -f

# View logs (Production)
kubectl --context gke_flowie-app-367611_europe-west9_flowie-autopilot-private-cluster \
  logs -l app=changelog-api -f

# Check deployment status
kubectl get all -l app=changelog-api

# Port forward for testing
kubectl port-forward svc/changelog-api 8080:80
curl http://localhost:8080/health
```

## Key Configuration Differences

| Setting | Demo | Staging | Production |
|---------|------|---------|------------|
| Replicas | 2 | 2 | 3 |
| CPU Request | 100m | 100m | 200m |
| Memory Request | 128Mi | 128Mi | 256Mi |
| CPU Limit | 500m | 500m | 1000m |
| Memory Limit | 512Mi | 512Mi | 1Gi |
| Database IP | 10.1.0.8 | 10.9.80.5 | 10.23.48.5 |

## Next Steps Checklist

- [ ] Set database passwords in all three environments
- [ ] Create `changelog` database in Cloud SQL for all environments
- [ ] Create Helm chart and push to artifact registry
- [ ] Deploy to Demo environment first
- [ ] Test in Demo thoroughly
- [ ] Deploy to Staging environment
- [ ] Test in Staging
- [ ] Deploy to Production environment
- [ ] Set up monitoring/alerting
- [ ] Document API endpoints for team
- [ ] Add to internal service catalog

## Important Notes

1. **Follow the deployment order:** Demo → Staging → Production
2. **Database passwords** must be unique and secure for each environment
3. **Test thoroughly** in Demo before promoting to Staging
4. **Never deploy directly to Production** without testing in Staging first
5. **Use version management:** Always use the `versions.sh` script for consistency
6. **Monitor deployments:** Watch logs and pods after each deployment
7. **Rollback plan:** Use `helmfile diff` to preview changes, and `kubectl rollout undo` if needed

## Support

- Changelog repo: https://github.com/FlowieAI/changelog
- k8s-deployments repo: https://github.com/FlowieAI/k8s-deployments
- For issues: Contact DevOps team or check k8s-deployments documentation
