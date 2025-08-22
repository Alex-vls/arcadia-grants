# Arcadia Grants - Deployment Guide

## Overview

This guide covers the complete deployment process for the Arcadia Grants platform, including local development, staging, and production environments.

## Prerequisites

### System Requirements
- **CPU**: 4+ cores (8+ recommended for production)
- **RAM**: 8GB+ (16GB+ recommended for production)
- **Storage**: 100GB+ SSD
- **OS**: Linux (Ubuntu 20.04+ recommended)

### Software Requirements
- **Docker**: 20.10+
- **Docker Compose**: 2.0+
- **Kubernetes**: 1.24+ (for production)
- **kubectl**: Latest version
- **Helm**: 3.8+ (for production)
- **Git**: Latest version

### Network Requirements
- **Ports**: 80, 443, 8080, 3000, 5432, 6379
- **SSL Certificates**: Let's Encrypt or custom certificates
- **Domain**: Configured DNS records

## Local Development Setup

### 1. Clone Repository
```bash
git clone https://github.com/arcadia-grants/arcadia-grants.git
cd arcadia-grants
```

### 2. Environment Configuration
```bash
# Copy environment template
cp .env.example .env

# Edit environment variables
nano .env
```

### 3. Start Development Environment
```bash
# Start all services
make up

# Or start individual services
make backend-run
make frontend-start
```

### 4. Verify Installation
```bash
# Check backend health
curl http://localhost:8080/health

# Check frontend
curl http://localhost:3000

# Check database
docker exec -it arcadia-grants-postgres-1 psql -U arcadia_user -d arcadia_grants
```

## Staging Deployment

### 1. Prepare Staging Environment
```bash
# Create staging namespace
kubectl create namespace arcadia-grants-staging

# Apply staging configurations
kubectl apply -f k8s/namespace.yaml
kubectl apply -f k8s/configmap.yaml
kubectl apply -f k8s/secret.yaml
```

### 2. Deploy Infrastructure
```bash
# Deploy PostgreSQL
kubectl apply -f k8s/postgres.yaml

# Deploy Redis
kubectl apply -f k8s/redis.yaml

# Wait for services to be ready
kubectl wait --for=condition=ready pod -l app=postgres -n arcadia-grants-staging
kubectl wait --for=condition=ready pod -l app=redis -n arcadia-grants-staging
```

### 3. Deploy Applications
```bash
# Deploy backend
kubectl apply -f k8s/backend.yaml

# Deploy frontend
kubectl apply -f k8s/frontend.yaml

# Deploy ingress
kubectl apply -f k8s/ingress.yaml
```

### 4. Configure Monitoring
```bash
# Deploy monitoring stack
kubectl apply -f k8s/monitoring.yaml

# Verify monitoring
kubectl get servicemonitors -n arcadia-grants-staging
```

## Production Deployment

### 1. Production Environment Setup

#### A. Kubernetes Cluster
```bash
# Create production cluster (example with GKE)
gcloud container clusters create arcadia-grants-prod \
  --zone=us-central1-a \
  --num-nodes=3 \
  --machine-type=e2-standard-4 \
  --enable-autoscaling \
  --min-nodes=3 \
  --max-nodes=10

# Configure kubectl
gcloud container clusters get-credentials arcadia-grants-prod --zone=us-central1-a
```

#### B. Install Required Tools
```bash
# Install Helm
curl https://get.helm.sh/helm-v3.12.0-linux-amd64.tar.gz | tar xz
sudo mv linux-amd64/helm /usr/local/bin/

# Install cert-manager
helm repo add jetstack https://charts.jetstack.io
helm repo update
helm install cert-manager jetstack/cert-manager \
  --namespace cert-manager \
  --create-namespace \
  --set installCRDs=true

# Install Prometheus Operator
helm repo add prometheus-community https://prometheus-community.github.io/helm-charts
helm install prometheus prometheus-community/kube-prometheus-stack \
  --namespace monitoring \
  --create-namespace
```

### 2. Production Configuration

#### A. Update Secrets
```bash
# Generate production secrets
kubectl create secret generic arcadia-grants-secrets \
  --from-literal=DB_PASSWORD="$(openssl rand -base64 32)" \
  --from-literal=REDIS_PASSWORD="$(openssl rand -base64 32)" \
  --from-literal=JWT_SECRET="$(openssl rand -base64 64)" \
  --from-literal=API_KEY_SECRET="$(openssl rand -base64 64)" \
  --from-literal=BLOCKCHAIN_PRIVATE_KEY="your_private_key" \
  --from-literal=TELEGRAM_BOT_TOKEN="your_bot_token" \
  --from-literal=TELEGRAM_CHAT_ID="your_chat_id" \
  --namespace=arcadia-grants
```

#### B. Update ConfigMap
```bash
# Edit production configuration
kubectl edit configmap arcadia-grants-config -n arcadia-grants
```

### 3. Deploy Production Stack
```bash
# Apply all resources
kubectl apply -k k8s/

# Or deploy step by step
kubectl apply -f k8s/namespace.yaml
kubectl apply -f k8s/configmap.yaml
kubectl apply -f k8s/secret.yaml
kubectl apply -f k8s/postgres.yaml
kubectl apply -f k8s/redis.yaml
kubectl apply -f k8s/backend.yaml
kubectl apply -f k8s/frontend.yaml
kubectl apply -f k8s/ingress.yaml
kubectl apply -f k8s/monitoring.yaml
```

### 4. SSL Certificate Setup
```bash
# Create ClusterIssuer for Let's Encrypt
cat <<EOF | kubectl apply -f -
apiVersion: cert-manager.io/v1
kind: ClusterIssuer
metadata:
  name: letsencrypt-prod
spec:
  acme:
    server: https://acme-v02.api.letsencrypt.org/directory
    email: admin@arcadia-grants.com
    privateKeySecretRef:
      name: letsencrypt-prod
    solvers:
    - http01:
        ingress:
          class: nginx
EOF
```

### 5. DNS Configuration
```bash
# Get ingress IP
kubectl get ingress -n arcadia-grants

# Configure DNS records
# A record: arcadia-grants.com -> <INGRESS_IP>
# A record: www.arcadia-grants.com -> <INGRESS_IP>
# A record: api.arcadia-grants.com -> <INGRESS_IP>
```

## CI/CD Pipeline

### 1. GitHub Actions Setup

#### A. Repository Secrets
Configure the following secrets in your GitHub repository:
- `KUBE_CONFIG_STAGING`: Base64 encoded kubeconfig for staging
- `KUBE_CONFIG_PROD`: Base64 encoded kubeconfig for production
- `DOCKER_REGISTRY`: Container registry URL
- `DOCKER_USERNAME`: Registry username
- `DOCKER_PASSWORD`: Registry password

#### B. Enable Actions
The CI/CD pipeline is automatically triggered on:
- Push to `main` branch → Deploy to production
- Push to `develop` branch → Deploy to staging
- Pull requests → Run tests only

### 2. Manual Deployment
```bash
# Build and push images
make build-images
make push-images

# Deploy to specific environment
make deploy-staging
make deploy-production
```

## Monitoring and Observability

### 1. Prometheus Metrics
```bash
# Access Prometheus
kubectl port-forward svc/prometheus-kube-prometheus-prometheus 9090:9090 -n monitoring

# Access Grafana
kubectl port-forward svc/prometheus-grafana 3000:80 -n monitoring
```

### 2. Logs
```bash
# View application logs
kubectl logs -f deployment/arcadia-grants-backend -n arcadia-grants
kubectl logs -f deployment/arcadia-grants-frontend -n arcadia-grants

# View database logs
kubectl logs -f statefulset/postgres -n arcadia-grants
```

### 3. Alerts
Configure alert notifications:
- **Email**: Configure SMTP settings in Alertmanager
- **Slack**: Add Slack webhook URL
- **Telegram**: Configure Telegram bot

## Security Hardening

### 1. Network Policies
```bash
# Apply network policies
kubectl apply -f k8s/network-policies.yaml
```

### 2. Pod Security Standards
```bash
# Enable Pod Security Standards
kubectl label namespace arcadia-grants pod-security.kubernetes.io/enforce=restricted
kubectl label namespace arcadia-grants pod-security.kubernetes.io/audit=restricted
kubectl label namespace arcadia-grants pod-security.kubernetes.io/warn=restricted
```

### 3. RBAC Configuration
```bash
# Apply RBAC rules
kubectl apply -f k8s/rbac.yaml
```

## Backup and Recovery

### 1. Database Backup
```bash
# Create backup job
kubectl apply -f k8s/backup-job.yaml

# Manual backup
kubectl exec -it postgres-0 -n arcadia-grants -- pg_dump -U arcadia_user arcadia_grants > backup.sql
```

### 2. Disaster Recovery
```bash
# Restore from backup
kubectl exec -i postgres-0 -n arcadia-grants -- psql -U arcadia_user arcadia_grants < backup.sql
```

## Scaling and Performance

### 1. Horizontal Pod Autoscaling
```bash
# Check HPA status
kubectl get hpa -n arcadia-grants

# Scale manually if needed
kubectl scale deployment arcadia-grants-backend --replicas=5 -n arcadia-grants
```

### 2. Resource Optimization
```bash
# Monitor resource usage
kubectl top pods -n arcadia-grants
kubectl top nodes

# Adjust resource limits
kubectl edit deployment arcadia-grants-backend -n arcadia-grants
```

## Troubleshooting

### Common Issues

#### 1. Pods Not Starting
```bash
# Check pod status
kubectl get pods -n arcadia-grants

# Check pod events
kubectl describe pod <pod-name> -n arcadia-grants

# Check logs
kubectl logs <pod-name> -n arcadia-grants
```

#### 2. Database Connection Issues
```bash
# Check database status
kubectl exec -it postgres-0 -n arcadia-grants -- pg_isready -U arcadia_user

# Check database logs
kubectl logs postgres-0 -n arcadia-grants
```

#### 3. Ingress Issues
```bash
# Check ingress status
kubectl get ingress -n arcadia-grants

# Check ingress controller logs
kubectl logs -f deployment/nginx-ingress-controller -n ingress-nginx
```

### Performance Issues
```bash
# Check resource usage
kubectl top pods -n arcadia-grants

# Check slow queries
kubectl exec -it postgres-0 -n arcadia-grants -- psql -U arcadia_user -c "SELECT * FROM pg_stat_activity WHERE state = 'active';"
```

## Maintenance

### 1. Regular Updates
```bash
# Update images
kubectl set image deployment/arcadia-grants-backend backend=arcadia-grants/backend:latest -n arcadia-grants
kubectl set image deployment/arcadia-grants-frontend frontend=arcadia-grants/frontend:latest -n arcadia-grants

# Rollout status
kubectl rollout status deployment/arcadia-grants-backend -n arcadia-grants
```

### 2. Database Maintenance
```bash
# Vacuum database
kubectl exec -it postgres-0 -n arcadia-grants -- psql -U arcadia_user -c "VACUUM ANALYZE;"

# Check database size
kubectl exec -it postgres-0 -n arcadia-grants -- psql -U arcadia_user -c "SELECT pg_size_pretty(pg_database_size('arcadia_grants'));"
```

### 3. Log Rotation
```bash
# Configure log rotation
kubectl apply -f k8s/logging-config.yaml
```

## Support and Documentation

### Useful Commands
```bash
# Get all resources
kubectl get all -n arcadia-grants

# Check events
kubectl get events -n arcadia-grants --sort-by='.lastTimestamp'

# Port forward for debugging
kubectl port-forward svc/arcadia-grants-backend-service 8080:8080 -n arcadia-grants
```

### Documentation Links
- [API Documentation](./API.md)
- [Architecture Overview](./ARCHITECTURE.md)
- [Security Guidelines](./SECURITY.md)
- [Troubleshooting Guide](./TROUBLESHOOTING.md)

### Support Channels
- **Email**: devops@arcadia-grants.com
- **Telegram**: @arcadia_grants_devops
- **GitHub Issues**: https://github.com/arcadia-grants/arcadia-grants/issues
