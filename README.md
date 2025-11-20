# Kubernetes Admission Webhook (Go)

A high-performance, secure, and modular Kubernetes Admission Webhook written in Go. This project demonstrates how to build a Validating and Mutating Admission Controller from scratch using standard Go libraries.

## 🚀 Features

- **Validation**: Intercepts Pod creations and denies any Pod with the label `env: restricted`.
- **Mutation**: Automatically injects an annotation `checked-by: my-webhook` to every Pod.
- **Zero Dependencies**: Built primarily with the Go standard library and `k8s.io/api` (no heavy frameworks like Kubebuilder or Controller-Runtime, making it easy to learn and debug).
- **Secure**: Runs over HTTPS with TLS support.
- **Production Ready**: Includes Dockerfile, graceful shutdown, and structured logging.

## 📋 Prerequisites

- **Go**: 1.23+
- **Docker**: For building the container image.
- **Kubernetes Cluster**: Kind, Minikube, or any remote cluster.
- **kubectl**: Configured to talk to your cluster.

## 🛠️ Installation & Deployment

### 1. Build the Docker Image

```bash
docker build -t webhook-server:latest .
```

If you are using **Kind**, load the image directly:
```bash
kind load docker-image webhook-server:latest
```

### 2. Generate TLS Certificates

Kubernetes Webhooks require HTTPS. You can generate self-signed certificates for testing:

```bash
mkdir -p certs
openssl req -nodes -new -x509 -keyout certs/ca.key -out certs/ca.crt -subj "/CN=Admission Controller Webhook Demo CA"
openssl req -nodes -new -keyout certs/tls.key -out certs/tls.csr -subj "/CN=webhook-server.default.svc"
openssl x509 -req -in certs/tls.csr -CA certs/ca.crt -CAkey certs/ca.key -CAcreateserial -out certs/tls.crt
```

Create the Kubernetes Secret:
```bash
kubectl create secret tls webhook-server-tls \
    --cert=certs/tls.crt \
    --key=certs/tls.key \
    --dry-run=client -o yaml | kubectl apply -f -
```

### 3. Deploy the Webhook

```bash
kubectl apply -f deploy/deployment.yaml
```

### 4. Register with Kubernetes

**Critical Step**: You must inject the CA Bundle into the webhook configuration so the API server trusts your self-signed cert.

```bash
CA_BUNDLE=$(cat certs/ca.crt | base64 | tr -d '\n')
sed -i "s/caBundle: .*/caBundle: ${CA_BUNDLE}/g" deploy/webhook-config.yaml
kubectl apply -f deploy/webhook-config.yaml
```

## 🧪 Usage & Verification

### Test Validation (Should Fail)

Try to create a Pod that violates the policy:

```yaml
# test-deny.yaml
apiVersion: v1
kind: Pod
metadata:
  name: test-deny
  labels:
    env: restricted
spec:
  containers:
  - name: nginx
    image: nginx
```

```bash
kubectl apply -f test-deny.yaml
# Error from server: admission webhook "validate.example.com" denied the request: Pods with label 'env: restricted' are not allowed
```

### Test Mutation (Should Succeed)

Create a standard Pod:

```yaml
# test-mutate.yaml
apiVersion: v1
kind: Pod
metadata:
  name: test-mutate
spec:
  containers:
  - name: nginx
    image: nginx
```

```bash
kubectl apply -f test-mutate.yaml
kubectl get pod test-mutate -o yaml | grep "checked-by"
# Output: checked-by: my-webhook
```

## 🧑‍💻 Development

### Run Unit Tests
```bash
go test ./pkg/admission/...
```

### Build Locally
```bash
go build -o webhook cmd/webhook/main.go
```

## 📂 Project Structure

```text
.
├── cmd/webhook/main.go       # Server entrypoint, TLS setup
├── pkg/admission/
│   ├── handler.go            # HTTP handlers for AdmissionReview
│   ├── logic.go              # Core business logic (Validate/Mutate)
│   └── logic_test.go         # Unit tests
├── deploy/                   # Kubernetes manifests
├── Dockerfile                # Multi-stage Docker build
└── go.mod                    # Go dependencies
```
