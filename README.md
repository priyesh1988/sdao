# 🚀 SDAO v5 — High-Availability AWS Control Plane

> Software-Defined AWS Orchestrator with Drift Detection, HA, Observability

---

## 🌟 What’s New

✔ Full S3 reconciliation with bucket policy drift detection  
✔ Distributed DynamoDB lock renewal with TTL  
✔ Prometheus metrics integration  
✔ Grafana dashboard JSON  
✔ Kubernetes HA deployment (replicas=3)  

---

## 🧠 Architecture

Controller → Leader Lock (TTL) → EC2/S3 Reconciliation  
                           ↓  
                     Prometheus Metrics  
                           ↓  
                        Grafana  

---

## 🚀 How To Use

### 1️⃣ Configure AWS

export AWS_ACCESS_KEY_ID=xxx  
export AWS_SECRET_ACCESS_KEY=xxx  
export AWS_REGION=us-east-1  

### 2️⃣ Build

go build -o sdao ./cmd/sdao  

### 3️⃣ Run

./sdao  

### 4️⃣ Kubernetes HA

kubectl apply -f deploy/k8s/ha-deployment.yaml  

---

## 📊 Observability

Metrics endpoint:

http://localhost:2112/metrics  

Import dashboard:

deploy/grafana/dashboard.json  

---

## ✅ Successful Execution

✔ Bucket exists or created  
✔ Policy matches desired state  
✔ Lock acquired or renewed  
✔ Metrics incremented  
✔ Reconciliation complete  

---

## ❌ Failure Scenarios

### Bucket Policy Drift

Policy mismatch detected  
Bucket policy updated  

### Lock Contention

Another leader active  
Instance in standby  

### AWS Failure

AccessDenied  
InvalidBucketName  

---

Generated: 2026-02-25T00:32:04.465863 UTC