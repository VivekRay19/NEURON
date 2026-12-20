# NEURON Product Vision

## What NEURON Is

**NEURON is an application-aware, system-wide workload distribution platform that intelligently combines the computing resources of multiple computers.**

It allows a network of computers to work together as a unified compute fabric, discovering and offloading eligible computational tasks from supported applications to available workers in the cluster.

## The Problem

Modern computers often sit underutilized. A laptop may have 16 cores but only use 2 for a video render, while a desktop on the same network sits idle. At the same time, applications that could benefit from distributed computing â€” video encoding, 3D rendering, scientific simulation, AI inference â€” remain confined to a single machine.

NEURON solves this by:

1. **Discovering** supported applications and their computational workloads
2. **Identifying** which work can be safely distributed
3. **Matching** work to available workers based on capability and capacity
4. **Executing** distributed tasks with checkpointing and fault tolerance
5. **Returning** results seamlessly to the originating application

## Operating Modes

### 1. Application Distribution (Manual)

The user selects specific applications to accelerate. NEURON identifies eligible work exposed through supported application integrations and distributes it.

**Example:** A user selects Blender for rendering. NEURON detects the Blender integration, extracts tile rendering tasks, and distributes them across the cluster.

### 2. System-wide Automatic Distribution

The user enables automatic mode. NEURON examines supported applications across the entire host computer, identifies available offloading opportunities, and distributes eligible work across the cluster without per-application selection.

**Example:** Automatic mode enabled. NEURON monitors the system, detects a Premiere Pro export and a Python ML training job, and distributes both according to resource availability.

### 3. Hybrid Distribution

The user specifies preferred workload allocation while NEURON dynamically adjusts distribution based on actual resource availability and machine load.

**Example:** User sets "prefer offloading video encoding" but NEURON automatically allocates render tiles to the GPU worker and Monte Carlo tasks to CPU workers based on real-time capacity.

## Product Principles

### Honest Capability Boundaries

**NEURON does not claim that arbitrary Windows applications can automatically have their internal processes split across different computers.**

The platform distinguishes between:

| Layer | What NEURON Does | What NEURON does not Do |
|-------|-----------------|------------------------|
| Application Discovery | Lists installed supported applications | Cannot reverse-engineer unsupported apps |
| Resource Monitoring | Reports CPU, memory, GPU usage | Cannot profile internal app threads |
| Workload Identification | Extracts tasks from *supported* integrations | Cannot automatically parallelize serial code |
| Task Extraction | Uses application-specific adapters | Cannot inject distribution into closed binaries |
| Remote Execution | Runs tasks on workers | Cannot migrate running process state |
| Result Collection | Aggregates and returns results | Cannot patch application memory directly |

An application may be **visible and monitored** without currently supporting **workload offloading**.

### Supported vs. Unsupported Applications

| Status | Meaning |
|--------|---------|
| **Supported** | Application adapter exists; eligible work can be extracted and distributed |
| **Monitored** | Application is discovered; resources tracked; no offloading yet |
| **Unsupported** | No adapter; NEURON cannot interact with its internal computation |

### Host and Worker Responsibilities

**Host (Coordinator Machine):**
- Runs the NEURON coordinator
- Discovers applications and monitors resources
- Submits jobs to the cluster
- Receives aggregated results

**Worker (Remote Machine):**
- Runs the NEURON worker agent
- Registers capabilities (CPU cores, memory, GPU, supported task types)
- Pulls tasks, executes them, returns results
- Sends heartbeats with resource utilization

## Current Capabilities (Implemented)

| Capability | Status | Details |
|------------|--------|---------|
| Coordinator-Worker Architecture | âœ… | gRPC, lease-based scheduling, SQLite persistence |
| Workload: Monte Carlo Pi | âœ… | Full implementation with checkpointing |
| Workload: Mandelbrot | âœ… | Tile-based rendering, HSV coloring |
| Advanced Scheduling (M9) | âœ… | Fair-share, priority aging, resource-aware matching |
| Fault Tolerance (M10) | âœ… | Lease fencing, checkpointing, partition handling, restart recovery |
| Dashboard | âœ… | Web UI with WebSocket real-time updates |
| Worker Setup Wizard | âœ… | mDNS discovery, guided configuration |

## Future Application Ecosystem

NEURON aims to build an ecosystem of application integrations:

| Category | Target Applications | Integration Approach |
|----------|---------------------|---------------------|
| Development | VS Code, JetBrains IDEs, compilers | Build task offloading, test parallelization |
| Web Browsers | Chrome, Firefox, Edge | WASM workload offloading, rendering tasks |
| Video Editors | Premiere Pro, DaVinci Resolve, FFmpeg | Frame encoding, effects processing |
| Image Editors | Photoshop, GIMP, Affinity | Filter application, batch processing |
| 3D Rendering | Blender, Maya, Cinema 4D | Tile/frame rendering, simulation baking |
| CLI Tools | FFmpeg, ImageMagick, Python scripts | Argument-parallel task generation |
| AI Workloads | PyTorch, TensorFlow, ONNX Runtime | Model inference, training data prep |

**Integration is never automatic.** Each application requires a dedicated adapter that understands its workload format, input dependencies, and output aggregation.

## The Vision in Practice

### Today: Developer/Researcher Tool

A developer runs a Monte Carlo simulation or Mandelbrot render on their laptop, offloads it to a cluster of 3 other machines on the same Wi-Fi, and gets results 4x faster. The dashboard shows real-time progress, worker health, and resource utilization.

### Tomorrow: Creative Professional Workflow

A video editor exports a project from DaVinci Resolve. NEURON detects the export, splits frames across the cluster, assembles the result, and delivers the encoded video â€” all while the editor continues working on their timeline.

### Future: Invisible System-Wide Acceleration

NEURON runs in the background. When the user opens Blender and starts a render, the tiles automatically distribute. When they run a PyTorch training job, batches distribute. When they compile a large project, object files distribute. The user never configures individual offloading â€” they just experience faster completion.

## What NEURON Is Not

- **Not a process migration system** â€” Cannot move running processes between machines
- **Not a universal parallelizer** â€” Cannot automatically parallelize serial code
- **Not a container orchestrator** â€” Does not manage containers (Kubernetes, Docker Swarm)
- **Not a cloud platform** â€” Designed for LAN/private networks, not multi-tenant cloud
- **Not a replacement for application-native distribution** â€” Complements Blender's render farm, FFmpeg's frame parallelism, etc.

---

*See also: `docs/neuron_VISION.md` (long-form vision), `docs/ROADMAP.md` (milestone roadmap), `docs/ARCHITECTURE.md` (technical architecture)*
