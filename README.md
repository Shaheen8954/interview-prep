# 🖥️ DevOps Lab

A SadServers-style platform where you practice Linux, Docker, and Kubernetes skills by fixing broken servers through browser-based terminals.

## Architecture

```
┌──────────────────┐     HTTP/WS      ┌──────────────────┐    docker exec   ┌──────────────────┐
│  React Frontend  │ ◄──────────────► │   Go Backend     │ ◄─────────────► │  Scenario        │
│  (Xterm.js)      │                  │   (API + WS)     │                  │  Containers      │
│  :5173           │                  │   :8080           │                  │  (ephemeral)     │
└──────────────────┘                  └──────────────────┘                  └──────────────────┘
```

## Project Structure

```
interview-prep/
├── backend/                  # Go API + WebSocket proxy
│   ├── main.go               # Entry point, routes
│   ├── handlers/
│   │   ├── scenarios.go      # REST API handlers
│   │   └── terminal.go       # WebSocket ↔ Docker exec bridge
│   ├── models/
│   │   └── scenario.go       # Data models
│   ├── provisioner/
│   │   └── docker.go         # Docker container lifecycle
│   └── Dockerfile
├── frontend/                 # React + Xterm.js
│   ├── src/
│   │   ├── App.jsx           # Root component
│   │   ├── index.css         # Design system
│   │   └── components/
│   │       ├── ScenarioList.jsx  # Scenario cards
│   │       └── Lab.jsx          # Terminal + sidebar
│   ├── index.html
│   ├── vite.config.js
│   └── Dockerfile
├── scenarios/                # One folder per scenario
│   └── broken-nginx/
│       └── Dockerfile        # Broken nginx config
├── docker-compose.yml
└── README.md
```

---

## Prerequisites

| Tool       | Version  | Check                   |
|------------|----------|-------------------------|
| **Docker** | 24+      | `docker --version`      |
| **Docker Compose** | v2+ | `docker compose version` |
| **Go**     | 1.22+    | `go version`            |
| **Node.js**| 18+      | `node --version`        |

### Install Prerequisites (Ubuntu/Debian)

```bash
# Docker (if not installed)
curl -fsSL https://get.docker.com | sh
sudo usermod -aG docker $USER
# Log out and back in for group to take effect

# Go
sudo snap install go --classic
# OR
wget https://go.dev/dl/go1.22.5.linux-amd64.tar.gz
sudo tar -C /usr/local -xzf go1.22.5.linux-amd64.tar.gz
export PATH=$PATH:/usr/local/go/bin

# Node.js
curl -fsSL https://deb.nodesource.com/setup_20.x | sudo -E bash -
sudo apt-get install -y nodejs
```

---

## 🚀 Option A: Run with Docker Compose (Recommended)

This is the easiest way — no Go or Node.js installation needed.

```bash
# 1. Clone/navigate to the project
cd interview-prep

# 2. Build and start everything
docker compose up --build

# 3. Open in browser
#    Frontend: http://localhost:5173
#    Backend:  http://localhost:8080
```

**What happens:**
1. The `scenario-builder` service builds the scenario Docker images
2. The Go backend starts on port 8080
3. The React frontend starts on port 5173 with Vite dev server
4. The backend mounts `/var/run/docker.sock` to control Docker from inside the container

**To stop:**
```bash
docker compose down
```

---

## 🛠️ Option B: Run Locally (for development)

Better for development since you get hot-reload on both frontend and backend.

### Step 1: Build the scenario image

```bash
cd interview-prep

# Build the "broken nginx" scenario
docker build -t devops-lab/broken-nginx:latest ./scenarios/broken-nginx/
```

### Step 2: Start the Go backend

```bash
cd backend

# Install dependencies
go mod init devops-lab
go mod tidy

# Run the server
go run .
```

The API server will start on **http://localhost:8080**.

### Step 3: Start the React frontend

```bash
# In a new terminal
cd frontend

# Install dependencies
npm install

# Start dev server
npm run dev
```

The frontend will start on **http://localhost:5173** with hot-reload.

### Step 4: Open your browser

Go to **http://localhost:5173**

1. You'll see the scenario dashboard with cards
2. Click a scenario card (e.g., "Fix the Broken Nginx Server")
3. A Docker container spins up and a terminal appears
4. Fix the issue in the terminal
5. Click **"Check My Solution"** to validate

---

## 🧪 Test the API Manually

```bash
# List scenarios
curl http://localhost:8080/api/scenarios | jq

# Start a scenario (returns session ID)
curl -X POST http://localhost:8080/api/scenarios/broken-nginx/start | jq

# Check solution (replace SESSION_ID)
curl -X POST http://localhost:8080/api/sessions/SESSION_ID/check | jq

# Stop session
curl -X DELETE http://localhost:8080/api/sessions/SESSION_ID | jq
```

---

## 🎯 How to Solve "Fix the Broken Nginx Server"

<details>
<summary>Click to reveal hints</summary>

1. Try starting nginx: `nginx` or `service nginx start`
2. Look at the error message — it mentions a config problem
3. Check the config: `cat /etc/nginx/sites-available/default`
4. Find the typo: `listn` should be `listen`
5. Fix it: `sed -i 's/listn/listen/' /etc/nginx/sites-available/default`
6. Start nginx: `nginx`
7. Verify: `curl localhost`
8. Click **"Check My Solution"** in the sidebar

</details>

---

## 📦 Adding New Scenarios

1. Create a new folder under `scenarios/`:

```bash
mkdir scenarios/my-new-scenario
```

2. Write a Dockerfile that sets up the "broken" state:

```dockerfile
FROM ubuntu:22.04
RUN apt-get update && apt-get install -y <packages>
# Break something
RUN <break command>
CMD ["/bin/bash"]
```

3. Build the image:

```bash
docker build -t devops-lab/my-new-scenario:latest ./scenarios/my-new-scenario/
```

4. Add the scenario to `backend/handlers/scenarios.go` in the `NewScenarioHandler` function:

```go
{
    ID:          "my-new-scenario",
    Title:       "My New Scenario",
    Description: "Description of what's broken...",
    Difficulty:  "medium",
    Image:       "devops-lab/my-new-scenario:latest",
    CheckCmd:    "your-validation-command",
    TimeLimit:   15,
},
```

5. Restart the backend.

---

## 🔧 Troubleshooting

| Problem | Solution |
|---------|----------|
| `Cannot connect to Docker daemon` | Make sure Docker is running: `sudo systemctl start docker` |
| `Permission denied` on Docker socket | Add yourself to docker group: `sudo usermod -aG docker $USER`, then log out/in |
| Backend can't create containers | Verify Docker socket mount in docker-compose.yml |
| WebSocket connection fails | Check that the Vite proxy config matches the backend port |
| Scenario image not found | Run `docker build -t devops-lab/broken-nginx:latest ./scenarios/broken-nginx/` |

---

## Tech Stack

| Component | Technology |
|-----------|-----------|
| Backend API | Go + Gin |
| WebSocket Proxy | Go + gorilla/websocket |
| Container Management | Docker SDK for Go |
| Frontend | React 18 + Vite |
| Terminal Emulator | Xterm.js v5 |
| Styling | Vanilla CSS (dark theme) |
| Container Runtime | Docker |
