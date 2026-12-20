# NEURON Application Integrations

## Overview

This document describes the adapter ecosystem for neuron, providing examples for development environments, web browsers, video editors, image editors, 3D rendering applications, command-line tools, and AI workloads.

For each application, we explain possible integration approaches and technical limitations.

**Implementation status:** The adapter SDK itself is implemented in M12
([ADAPTER_SDK.md](ADAPTER_SDK.md), [ADAPTER_DEVELOPMENT.md](ADAPTER_DEVELOPMENT.md),
[WORKLOAD_RUNTIME.md](WORKLOAD_RUNTIME.md)). The application-specific integrations
below remain *proposed* unless explicitly marked otherwise. NEURON does not support
arbitrary applications automatically: each integration requires a dedicated
adapter that understands the application's workload format, input dependencies,
and output aggregation.

---

## Integration Architecture

### Adapter Interface (Implemented M12)

```go
type ApplicationAdapter interface {
    Manifest() AdapterManifest
    OptionalCapabilities() []AdapterCapability
    Discover(ctx context.Context, scope ApplicationScope) ([]DiscoveredWorkload, error)
    Plan(ctx context.Context, request WorkloadRequest) (WorkloadPlan, error)
    Validate(ctx context.Context, plan WorkloadPlan) error
    AggregateResults(ctx context.Context, plan WorkloadPlan, results []TaskResult) (ApplicationResult, error)
    OnWorkloadStateChange(ctx context.Context, workloadID string, oldState, newState WorkloadState) error
}
```

The reference implementation is `examples/adapters/batch-text-analysis`.

### Integration Lifecycle

```
1. Adapter Discovery
   â”œâ”€â”€ Scan for running supported applications
   â”œâ”€â”€ Detect application version and capabilities
   â””â”€â”€ Report to coordinator as available workload source

2. Workload Discovery (User or Automatic)
   â”œâ”€â”€ User selects application/workload in dashboard
   â”œâ”€â”€ Adapter queries application for offloadable work
   â””â”€â”€ Presents workload options (e.g., "Render frames 1-100", "Encode video")

3. Task Extraction
   â”œâ”€â”€ Adapter converts workload to NEURON tasks
   â”œâ”€â”€ Defines input dependencies (files, assets)
   â”œâ”€â”€ Specifies compatibility requirements
   â””â”€â”€ Submits job to coordinator

4. Distributed Execution
   â”œâ”€â”€ Workers pull tasks
   â”œâ”€â”€ Execute with checkpointing
   â”œâ”€â”€ Return results

5. Result Aggregation
   â”œâ”€â”€ Adapter collects task results
   â”œâ”€â”€ Assembles final output (image, video, model, etc.)
   â”œâ”€â”€ Returns to application or saves artifact
```

---

## Development Environments

### VS Code

| Aspect | Details |
|--------|---------|
| **Workload Types** | Build compilation, test parallelization, linting, type checking |
| **Integration Approach** | VS Code Extension â†’ Language Server Protocol â†’ Task API |
| **Task Extraction** | Parse `tasks.json`, detect build systems (msbuild, cmake, ninja, gradle) |
| **Input Dependencies** | Source files, headers, build configs, SDK paths |
| **Output** | Object files, test results, lint diagnostics |
| **Limitations** | Incremental builds hard to parallelize; MSBuild not designed for distribution; requires project-specific config |

### JetBrains IDEs (IntelliJ, PyCharm, CLion, Rider)

| Aspect | Details |
|--------|---------|
| **Workload Types** | Build, test, inspection, code generation |
| **Integration Approach** | IDE Plugin â†’ External Build System API |
| **Task Extraction** | Gradle/Maven/Gradle tasks, CMake targets, pytest suites |
| **Input Dependencies** | Source roots, module dependencies, SDK |
| **Output** | Compiled classes, test reports, inspection results |
| **Limitations** | IDE internal build logic not exposed; Gradle daemon not distributable |

### Compilers (MSVC, Clang, GCC)

| Aspect | Details |
|--------|---------|
| **Workload Types** | Compilation units (`.c`/`.cpp` â†’ `.o`) |
| **Integration Approach** | Distcc-style protocol or custom wrapper |
| **Task Extraction** | Parse compilation database (`compile_commands.json`) |
| **Input Dependencies** | Source file + all transitive headers |
| **Output** | Object files (`.o`, `.obj`) |
| **Limitations** | Precompiled headers complex; link step not distributable; Windows MSVC PDB merging complex |

---

## Web Browsers

### Chrome / Firefox / Edge

| Aspect | Details |
|--------|---------|
| **Workload Types** | WASM execution, WebGPU compute, canvas rendering, video decode |
| **Integration Approach** | Browser Extension + Native Messaging Host |
| **Task Extraction** | WASM modules, WebGPU compute shaders, OffscreenCanvas |
| **Input Dependencies** | WASM bytecode, shader source, texture assets |
| **Output** | Computation results, rendered frames |
| **Limitations** | Sandbox restricts native code; WebGPU not universally available; browser process isolation prevents direct memory sharing |

---

## Video Editors

### DaVinci Resolve

| Aspect | Details |
|--------|---------|
| **Workload Types** | Frame encoding, Fusion composition rendering, color grading LUT application |
| **Integration Approach** | Resolve Scripting API (Python/Lua) + Render Queue monitoring |
| **Task Extraction** | Timeline â†’ individual frames or frame ranges; Fusion compositions as separate jobs |
| **Input Dependencies** | Media files (footage, audio), Fusion macros, LUTs, project settings |
| **Output** | Encoded frames (ProRes, DNxHR, H.264/HEVC), EXR sequences |
| **Limitations** | Render queue not designed for external control; Fusion compositions may have inter-frame dependencies; GPU effects require compatible GPU on workers |

### Adobe Premiere Pro

| Aspect | Details |
|--------|---------|
| **Workload Types** | Frame encoding, effects rendering, Lumetri color, After Effects compositions |
| **Integration Approach** | CEP/UXP Panel + ExtendScript/JS API |
| **Task Extraction** | Sequence â†’ frame ranges; After Effects comps as separate workloads |
| **Input Dependencies** | Project media, MOGRT templates, LUTs, plugin presets |
| **Output** | Encoded frames, MXF/OP1a, QuickTime, H.264/HEVC |
| **Limitations** | ExtendScript deprecated; UXP panel limited; no official render farm API; dynamic link with After Effects complex |

### FFmpeg (Standalone)

| Aspect | Details |
|--------|---------|
| **Workload Types** | Transcoding, filtering, concatenation, audio processing |
| **Integration Approach** | Argument-parallel wrapper; frame-level or segment-level distribution |
| **Task Extraction** | Split input into segments (GOP-aligned) or filter graph nodes |
| **Input Dependencies** | Source media, filter graphs, font files, subtitle files |
| **Output** | Encoded segments â†’ reassembly |
| **Limitations** | Filter graphs with temporal dependencies (optical flow, motion interpolation) not parallelizable; audio-video sync requires careful segment boundaries |

---

## Image Editors

### Adobe Photoshop

| Aspect | Details |
|--------|---------|
| **Workload Types** | Filter application (blur, sharpen, neural filters), batch processing, smart object rendering |
| **Integration Approach** | UXP Plugin + Batch/Action API |
| **Task Extraction** | Layer stack â†’ filter per layer/region; batch actions across files |
| **Input Dependencies** | PSD/PSB files, smart objects, LUTs, preset files |
| **Output** | Rendered layers, flattened images, PSD with applied filters |
| **Limitations** | UXP limited filesystem access; neural filters run on Adobe cloud; smart object rendering requires host Photoshop |

### GIMP

| Aspect | Details |
|--------|---------|
| **Workload Types** | Filter application, batch processing (BIMP), GEGL graph execution |
| **Integration Approach** | Python-Fu / Script-Fu + GEGL operation graph |
| **Task Extraction** | GEGL operation graph â†’ individual operations or tile-based |
| **Input Dependencies** | XCF files, brushes, patterns, gradients |
| **Output** | Processed layers, exported images |
| **Limitations** | Single-threaded core; GEGL graph dependencies complex; Python-Fu deprecated in GIMP 3.0 |

---

## 3D Rendering Applications

### Blender

| Aspect | Details |
|--------|---------|
| **Workload Types** | Frame rendering (Cycles, Eevee), tile rendering, simulation baking (fluid, smoke, cloth), geometry nodes evaluation |
| **Integration Approach** | Python API (`bpy`) + Render Farm protocol (Blender's built-in) |
| **Task Extraction** | 
- **Frame-based**: Frame range â†’ individual frames
- **Tile-based**: Single frame â†’ tile grid (Cycles supports native tile distribution)
- **Simulation**: Frame range â†’ cache files per frame |
| **Input Dependencies** | `.blend` file, textures (images, UDIM), HDRI, cache files, external libraries |
| **Output** | 
- Frames: EXR, PNG, OpenEXR Multilayer
- Simulations: `.bphys`, `.vdb`, Alembic cache
- Tile rendering: Individual tile EXRs â†’ reassembly |
| **Compatibility** | 
- Cycles: Native tile distribution, GPU (CUDA/OptiX/HIP/Metal) and CPU
- Eevee: Frame-based only, GPU required
- Workbench: Frame-based only |
| **Limitations** | 
- Scene complexity: Large scenes exceed worker VRAM
- Asset management: Textures must be accessible on all workers (packed or shared path)
- Python API: Not thread-safe; requires single-threaded coordinator
- Simulation baking: Inter-frame dependencies require sequential execution per frame |

### Maya / 3ds Max / Cinema 4D

| Aspect | Details |
|--------|---------|
| **Workload Types** | Arnold/V-Ray/Redshift rendering, simulation caching |
| **Integration Approach** | Native render queue + Python/MAXScript/C++ SDK |
| **Task Extraction** | Frame ranges, render layers, AOVs |
| **Input Dependencies** | Scene files, textures, IES profiles, cache files, plugin assets |
| **Output** | EXR (multilayer), AOVs, deep compositing data |
| **Limitations** | Proprietary SDKs; license management for render engines on workers; scene assembly complex |

---

## Command-Line Tools

### FFmpeg

| Aspect | Details |
|--------|---------|
| **Workload Types** | Transcoding, filtering, concatenation, audio processing, thumbnail generation |
| **Integration Approach** | Native argument parsing â†’ task graph â†’ segment distribution |
| **Task Extraction** | 
- **Segment-level**: Split by keyframes/GOP boundaries
- **Filter graph**: Decompose into independent filter chains
- **Audio**: Channel splitting, filter chains |
| **Input Dependencies** | Source files, font files, subtitle files, filter graph presets |
| **Output** | Encoded segments â†’ `concat` demuxer reassembly |
| **Limitations** | Temporal filters (optical flow, minterpolate) need neighbor frames; audio-video sync at segment boundaries |

### ImageMagick

| Aspect | Details |
|--------|---------|
| **Workload Types** | Batch convert, resize, filter, composite, montage |
| **Integration Approach** | Command parsing â†’ operation graph â†’ parallel execution |
| **Task Extraction** | Per-image operations; montage/composite as graph |
| **Input Dependencies** | Source images, fonts, ICC profiles, delegates |
| **Output** | Processed images, montages, animated GIFs |
| **Limitations** | Some operations inherently sequential (montage layout); delegate libraries (jpeg, png) may not be thread-safe |

### Python Scripts (Data Processing)

| Aspect | Details |
|--------|---------|
| **Workload Types** | Pandas/NumPy operations, scikit-learn training, multiprocessing.Pool workloads |
| **Integration Approach** | Decorator-based `@distributed` + pickle/cloudpickle serialization |
| **Task Extraction** | Function + arguments â†’ task; iterable â†’ map tasks |
| **Input Dependencies** | Pickled function + args, data files (Parquet, CSV, HDF5) |
| **Output** | Pickled return values, written files |
| **Limitations** | Serialization overhead; global state not captured; C extensions not pickleable; memory explosion with large data |

---

## AI Workloads

### PyTorch

| Aspect | Details |
|--------|---------|
| **Workload Types** | Model inference (batched), distributed data parallel training, hyperparameter search |
| **Integration Approach** | `torch.distributed` + custom autograd Function for checkpointing |
| **Task Extraction** | 
- **Inference**: Batch â†’ micro-batches
- **Training**: Data parallel (DDP) â€” NEURON manages worker group, not gradient sync
- **Hyperparameter**: Config space â†’ trial tasks |
| **Input Dependencies** | Model weights (`.pt`, `.safetensors`), tokenizer, dataset shards |
| **Output** | Inference predictions, model checkpoints, metrics |
| **GPU Requirements** | CUDA 11.8+, VRAM per worker â‰¥ model size + batch overhead |
| **Limitations** | 
- DDP requires fast interconnect (NVLink/InfiniBand) â€” LAN too slow for gradient sync
- NEURON suitable for *inference* and *independent training runs* (hyperparameter search), not synchronized distributed training
- Model sharding (FSDP, tensor parallel) not supported |

### TensorFlow

| Aspect | Details |
|--------|---------|
| **Workload Types** | Inference serving, distributed training (parameter server, mirrored strategy) |
| **Integration Approach** | `tf.distribute` + SavedModel format |
| **Task Extraction** | Similar to PyTorch |
| **Limitations** | Same as PyTorch â€” LAN unsuitable for synchronized training |

### ONNX Runtime

| Aspect | Details |
|--------|---------|
| **Workload Types** | Cross-platform model inference (CPU, CUDA, TensorRT, OpenVINO, CoreML) |
| **Integration Approach** | ONNX Runtime session + session options for execution providers |
| **Task Extraction** | Batched inputs â†’ micro-batches per worker |
| **Input Dependencies** | `.onnx` model, input tensors (numpy/ORT values) |
| **Output** | Inference results (numpy/ORT values) |
| **Advantages** | Execution provider abstraction; runs on CPU/GPU without app changes |
| **Limitations** | Dynamic shapes require profile; custom ops need compilation |

### Hugging Face Transformers / Diffusers

| Aspect | Details |
|--------|---------|
| **Workload Types** | LLM inference (batched), Stable Diffusion image generation, LoRA training |
| **Integration Approach** | `pipeline()` + `accelerate` + custom sharding |
| **Task Extraction** | Prompts â†’ batched generation; diffusion steps â†’ tile/region distribution |
| **Limitations** | 
- LLM KV cache sharing across workers not supported
- Diffusion: attention slicing, VAE tiling possible but complex
- Model weights (7B-70B+) exceed typical worker VRAM |

---

## Integration Limitations Summary

| Category | Common Limitations |
|----------|-------------------|
| **Process Isolation** | Cannot inject code into running process; must use exposed APIs |
| **Statefulness** | Applications with global state hard to distribute |
| **Licensing** | Render engines, codecs, plugins may require per-seat licenses |
| **Data Gravity** | Large assets (textures, models, datasets) must be accessible on workers |
| **Inter-task Dependencies** | Temporal/spatial dependencies limit parallelism |
| **Debugging** | Distributed execution harder to debug than local |
| **Determinism** | Floating-point differences across CPU/GPU architectures |

---

## Implementation Priority

| Priority | Application | Reason |
|----------|-------------|--------|
| 1 | Blender | Mature Python API, native tile rendering, open source |
| 2 | FFmpeg | CLI-based, natural segment parallelism, widely used |
| 3 | Python (PyTorch/ONNX) | Growing AI workload demand, inference parallelism |
| 4 | DaVinci Resolve | Strong scripting API, frame-level parallelism |
| 5 | ImageMagick | Batch image processing, natural per-file parallelism |
| 6 | GIMP | GEGL graph parallelization, open source |
| 7 | VS Code / JetBrains | Build/test offloading, developer productivity |
| 8 | Premiere Pro / Photoshop | Complex APIs, proprietary, limited external control |

---

*See also: `docs/WORKLOAD_ARCHITECTURE.md` (technical architecture), `docs/ADAPTIVE_SCHEDULING.md` (scheduling for integrations), `docs/ROADMAP.md` (milestone timeline for M18)*
