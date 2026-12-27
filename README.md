# 📒 Guestbook App — Docker · Kubernetes · OpenShift

![IBM Cloud](https://img.shields.io/badge/IBM%20Cloud-Deployed-0f62fe?style=flat-square&logo=ibm)
![Docker](https://img.shields.io/badge/Docker-Containerized-2496ED?style=flat-square&logo=docker)
![Kubernetes](https://img.shields.io/badge/Kubernetes-Orchestrated-326CE5?style=flat-square&logo=kubernetes)
![OpenShift](https://img.shields.io/badge/OpenShift-Deployed-EE0000?style=flat-square&logo=redhatopenshift)
![Go](https://img.shields.io/badge/Go-1.18-00ADD8?style=flat-square&logo=go)

> A full-stack containerized Guestbook web application built with **Go**, packaged with **Docker** using a multi-stage build, orchestrated with **Kubernetes**, and deployed to **IBM Cloud** via **OpenShift** — completed as the capstone project for the [IBM "Introduction to Containers w/ Docker, Kubernetes & OpenShift"](https://coursera.org/verify/P0DPQ1P9OC4O) course on Coursera.

---

## 🖥️ App Preview

The Guestbook is a real-time, two-panel web interface where users can:
- **Sign the guestbook** by submitting their name and a message
- **View all entries** live without refreshing the page

The frontend is built with vanilla HTML/CSS/JS in an IBM Design Language–inspired aesthetic, and the backend is a lightweight Go HTTP server exposing a RESTful `/guestbook` API.

---

## 🏗️ Architecture

```
┌─────────────────────────────────────────────────────────┐
│                     IBM Cloud / OpenShift               │
│                                                         │
│   ┌──────────────────────────────────────────────────┐  │
│   │            Kubernetes Deployment (3 Replicas)    │  │
│   │                                                  │  │
│   │   ┌──────────────────────────────────────────┐   │  │
│   │   │           Docker Container               │   │  │
│   │   │                                          │   │  │
│   │   │   ┌─────────────┐  ┌─────────────────┐  │   │  │
│   │   │   │  Go Backend │  │  Static Frontend│  │   │  │
│   │   │   │  (port 3000)│  │  HTML/CSS/JS    │  │   │  │
│   │   │   └─────────────┘  └─────────────────┘  │   │  │
│   │   └──────────────────────────────────────────┘   │  │
│   └──────────────────────────────────────────────────┘  │
│                         │                               │
│              LoadBalancer Service / Route               │
└─────────────────────────────────────────────────────────┘
```

---

## 🚀 Key Concepts Demonstrated

| Concept | Implementation |
|---|---|
| **Multi-stage Docker Build** | Go compiled in `golang:1.18`, binary copied to slim `ubuntu:18.04` |
| **Docker Image Optimization** | Final image contains only the binary + static assets — no Go toolchain |
| **Kubernetes Deployment** | 3 replicas; CPU/memory limits are set in `deployment.yaml` |
| **Kubernetes Service** | `LoadBalancer` type to expose the app externally |
| **OpenShift Route** | Automatic public URL via OpenShift Route resource |
| **RESTful API** | `GET /guestbook` and `POST /guestbook` endpoints in Go |
| **Concurrency Safety** | Go `sync.Mutex` for thread-safe in-memory data access |

---

## 📁 Project Structure

```
guestbook/
├── main.go              # Go HTTP server — API + static file serving
├── Dockerfile           # Multi-stage Docker build
├── deployment.yaml      # Kubernetes Deployment + Service
├── openshift.yaml       # OpenShift Deployment + Service + Route
├── README.md
└── public/
    ├── index.html       # App shell
    ├── style.css        # IBM-inspired dark theme UI
    └── script.js        # Fetch API calls, DOM rendering
```

---

## 🐳 Docker — Multi-Stage Build

The Dockerfile uses a **two-stage build** to keep the final image lean:

```dockerfile
# Stage 1 — Build the Go binary
FROM golang:1.18 AS builder
WORKDIR /app
COPY main.go .
RUN go mod init guestbook && go mod tidy
RUN go build -o main main.go

# Stage 2 — Minimal runtime image
FROM ubuntu:18.04
COPY --from=builder /app/main /app/guestbook
COPY public/index.html /app/public/index.html
COPY public/script.js /app/public/script.js
COPY public/style.css /app/public/style.css
WORKDIR /app
CMD ["./guestbook"]
EXPOSE 3000
```

**Why multi-stage?** The Go compiler and all build tools are discarded after Stage 1. The final image holds only the binary and the static files, not the Go toolchain.

---

## ⚙️ Run Locally

### Prerequisites
- [Go 1.18+](https://go.dev/dl/)
- [Docker](https://docs.docker.com/get-docker/)

### Option 1 — Run with Go directly

```bash
git clone https://github.com/Faddy01/Guestbook.git
cd Guestbook
go mod init guestbook && go mod tidy
go run main.go
```

Visit [http://localhost:3000](http://localhost:3000)

### Option 2 — Run with Docker

```bash
# Build the image
docker build -t guestbook .

# Run the container
docker run -p 3000:3000 guestbook
```

Visit [http://localhost:3000](http://localhost:3000)

---

## ☸️ Deploy to Kubernetes

```bash
# 1. Push your image to Docker Hub
docker tag guestbook your-dockerhub-username/guestbook:latest
docker push your-dockerhub-username/guestbook:latest

# 2. Update image name in deployment.yaml, then apply
kubectl apply -f deployment.yaml

# 3. Get the external IP
kubectl get service guestbook
```

The app will be available at the `EXTERNAL-IP` on port 3000.

---

## 🔴 Deploy to OpenShift (IBM Cloud)

```bash
# 1. Log in to OpenShift cluster
oc login --token=<your-token> --server=<your-server>

# 2. Apply OpenShift manifests
oc apply -f openshift.yaml

# 3. Get the public Route URL
oc get route guestbook
```

The app will be accessible at the URL shown in the `HOST/PORT` column.

---

## 🔌 API Reference

| Method | Endpoint | Description |
|---|---|---|
| `GET` | `/guestbook` | Returns all entries as JSON array |
| `POST` | `/guestbook` | Adds a new entry (JSON body required) |

**POST Request Body:**
```json
{
  "name": "Fawad UL HAQ",
  "message": "Deployed on IBM Cloud!"
}
```

**GET Response:**
```json
[
  {
    "id": 1,
    "name": "Fawad UL HAQ",
    "message": "Deployed on IBM Cloud!",
    "date": "2026-04-04"
  }
]
```

---

## ⚠️ Known limits

- Entries are kept in memory. They are lost on restart, and with 3 replicas each pod has its own list.
- `ubuntu:18.04` and Go 1.18 are past end of support, and the container runs as root.
- No automated tests.

---

## 📜 Certificate

This project was built as part of:

[![Coursera course certificate](docs/certificate.png)](https://coursera.org/verify/P0DPQ1P9OC4O)

**[Introduction to Containers w/ Docker, Kubernetes & OpenShift](https://coursera.org/verify/P0DPQ1P9OC4O)**
_Authorized by IBM · Offered through Coursera_

Verify certificate: [https://coursera.org/verify/P0DPQ1P9OC4O](https://coursera.org/verify/P0DPQ1P9OC4O)

---

## 🛠️ Technologies

- **Language:** Go 1.18
- **Containerization:** Docker (multi-stage build)
- **Orchestration:** Kubernetes
- **Platform:** IBM Cloud / OpenShift
- **Frontend:** HTML5, CSS3, Vanilla JavaScript (Fetch API)

---

## 👤 Author

<div align="center">

### Fawad Ul Haq

Cloud and DevOps Engineer

[![LinkedIn](https://img.shields.io/badge/LinkedIn-Connect-0A66C2?style=for-the-badge)](https://linkedin.com/in/fawad-ul-haq-9b80101b9)
[![GitHub](https://img.shields.io/badge/GitHub-Faddy01-181717?style=for-the-badge&logo=github)](https://github.com/Faddy01)
[![Certificate](https://img.shields.io/badge/IBM%20course-Certificate-054ADA?style=for-the-badge&logo=coursera&logoColor=white)](https://coursera.org/verify/P0DPQ1P9OC4O)

</div>

---

_Built and deployed as part of the IBM Developer Skills Network curriculum._
