# NEURON — Distributed Computing Desktop Application

[![Go Version](https://img.shields.io/badge/Go-1.26+-blue.svg)](https://golang.org)

NEURON is a distributed computing platform that lets a network of computers work together as a unified compute fabric. It is designed to be run as a desktop application on Windows.

On one computer you run NEURON as a **host** (coordinator). On the other computers on the same network you run it as a **worker**. The host manages the queue of work and distributes eligible tasks to the workers, which run them and return the results. Computers can share the load for workloads such as Monte Carlo simulation, Mandelbrot rendering, Blender 3D rendering, FFmpeg video processing, and AI inference.

![NEURON logo](assets/branding/neuron-icon.png)

## Quick Start — Windows

The fastest way to use NEURON is with the graphical desktop application. No command-line experience is required.

> **No downloadable release is currently published.** The Windows executable is not available as a pre-built download from GitHub Releases, and no installer (`.msi` or `.exe` setup) has been generated or verified. To run NEURON on Windows today, you build the desktop application from source following the [Building from source](#building-from-source) instructions below. The resulting executable is `neuron-desktop.exe`.

Once you have `neuron-desktop.exe`:

1. **Open `neuron-desktop.exe`.** Double-click the executable. No terminal is required.
2. **Follow the first-launch onboarding.** NEURON opens a setup window that guides you through your initial configuration.
3. **Set up your host.** Choose **Host** to make this computer the coordinator that manages the cluster and distributes work.
4. **Connect another computer.** On a second computer on the same local network, open `neuron-desktop.exe`, choose **Worker**, and connect it to the host's address (shown during host setup).
5. **Start using NEURON.** Once a worker is connected, you can submit and monitor distributed computing workloads from the desktop application.

Both computers should be on the same network and able to reach each other. See [First-time setup](#first-time-setup) for details.

## First-time setup

When you open `neuron-desktop.exe` for the first time, NEURON walks you through an onboarding flow:

- **Welcome** — Introduction to NEURON and getting started.
- **Role** — Choose whether this computer is a **Host** (coordinator) or a **Worker**.
  - A **Host** creates and manages a cluster. Other computers connect to it.
  - A **Worker** joins an existing cluster and contributes compute capacity.
- **Setup** — Configure how you want to set up your cluster (create a new cluster or join an existing one).
- **Complete** — Your computer is ready to start participating in distributed computing.

### Choosing host vs worker

| Role | What it does | Use when |
|------|--------------|----------|
| **Host** | Runs the coordinator that owns the job queue, tracks workers, assigns tasks, and aggregates results. | You want to create a cluster and manage work from this computer. |
| **Worker** | Connects to a host, pulls tasks, runs them, and returns results. | You want this computer to contribute compute capacity to an existing cluster. |

### Network requirements

- All participating computers must be on the same local network (LAN) and able to communicate with each other.
- The host computer must accept incoming connections on its coordination port from workers on the local network.
- Windows Firewall may need to allow the NEURON desktop application to communicate over the local network. See [docs/WINDOWS_LAN_SETUP.md](docs/WINDOWS_LAN_SETUP.md) and [docs/FIREWALL_TROUBLESHOOTING.md](docs/FIREWALL_TROUBLESHOOTING.md).

The onboarding screens guide you through host address, cluster name, and worker connection details. You do not need to edit configuration files to get started.

## System requirements

- **Operating system:** Windows (desktop application built and tested on Windows).
- **Network:** A local area network (LAN) connecting the host and worker computers.
- **Runtime:** Microsoft Edge WebView2 runtime is required to render the desktop application interface. The Wails build can download and install it automatically during setup (`webviewInstallMode: download`).
- **Hardware:** No minimum hardware specifications are documented. A typical desktop or laptop with a modern processor and adequate memory is recommended; more workers increase total cluster capacity.

## Building from source

These instructions are for developers or anyone who needs to produce `neuron-desktop.exe` themselves, since no pre-built downloadable release currently exists.

### Prerequisites

- **Go 1.26+** — [golang.org](https://golang.org)
- **Node.js 18+ and npm** — [nodejs.org](https://nodejs.org)
- **Wails CLI v2.17.2** — `go install github.com/wailsapp/wails/v2/cmd/wails@latest`
- **Microsoft Edge WebView2 runtime** (runtime dependency of the built application)

### Build the desktop application

From the repository root:

```powershell
wails build -platform windows -clean
```

This produces:

```
build/bin/neuron-desktop.exe
```

The executable name is `neuron-desktop.exe`. Double-click it to launch the desktop application.

### Alternative: desktop build script

The repository also includes `scripts\build-desktop.ps1`, which builds the coordinator, worker, and desktop binaries together and copies `neuron-desktop.exe` into `bin/`:

```powershell
.\scripts\build-desktop.ps1
```

Output: `bin\neuron-desktop.exe`

### Frontend development

The desktop UI is a React + TypeScript app built with Vite, located in `desktop/frontend/`.

```powershell
cd desktop/frontend
npm install
npm run dev        # development server
npm run build      # production build
```

## Project documentation

| Document | Description |
|----------|-------------|
| [Architecture](docs/ARCHITECTURE.md) | System architecture and components (coordinator, worker, gRPC, HTTP/WebSocket, SQLite). |
| [Development setup](docs/CLUSTER_SETUP.md) | Cluster setup and coordination guidance. |
| [Milestone progress](docs/MILESTONE_PROGRESS.md) | Implemented and planned milestones. |
| [Roadmap](docs/ROADMAP.md) | Detailed milestone breakdown and release planning. |
| [Windows LAN setup](docs/WINDOWS_LAN_SETUP.md) | Windows-specific local network deployment notes. |
| [Firewall troubleshooting](docs/FIREWALL_TROUBLESHOOTING.md) | Opening ports for coordinator-worker communication. |
| [Security](docs/security.md) | Security model and trusted-network guidance. |
| [Troubleshooting](docs/TROUBLESHOOTING.md) | Common issues and resolution steps. |

## Project status

NEURON is an active project with a functional Windows desktop application. The following describes what is currently implemented versus what remains planned.

### Implemented and verified

- **Windows desktop application** built with Wails v2.17.2 and React 18.
- **Executable:** `neuron-desktop.exe` (launchable by double-clicking; no terminal required).
- **First-launch onboarding** flow (Welcome → Role → Setup → Complete).
- **Host / worker configuration** — create a cluster as host or connect as a worker.
- **mDNS discovery** for finding coordinators on the local network.
- **Distributed workloads:** Monte Carlo Pi, Mandelbrot rendering, Blender 3D rendering, FFmpeg video processing, and AI inference.
- **Dashboard** for monitoring cluster state and jobs.
- **Go build/vet/test**, TypeScript/Vite build, and Wails production build all pass.

### Under development

- **Zero-CLI desktop experience** (M24) — further reducing setup steps so the application is usable without any command-line interaction.

### Future / planned

- **Physical multi-machine LAN validation** — cluster testing across multiple physical computers has not been completed.
- **Downloadable release** — no GitHub Release or installer artifact is currently published; `neuron-desktop.exe` must be built from source for now.
- **Native installer** — an NSIS installer is configured in `wails.json` but has not been generated or verified in this environment (`makensis` not installed).

## Contributing

1. Fork the repository
2. Create a feature branch
3. Make changes with tests
4. Run the full test suite
5. Submit a pull request

## Support

For issues and questions, please use the issue tracker.
