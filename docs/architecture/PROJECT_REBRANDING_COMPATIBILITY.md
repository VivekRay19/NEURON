# NEURON Project Rebranding Compatibility

This document records intentional compatibility aliases and technical identifiers
retained during the rebranding from **NEXUS** to **NEURON**.

## Overview

The project was officially renamed from NEXUS to NEURON. All public-facing
identifiers have been updated. Internal technical identifiers that cannot
safely be changed without breaking existing installations are retained as
backward-compatible aliases, documented here.

## Go Module Path

- **Old**: `github.com/nexus`
- **New**: `github.com/VivekRay19/NEURON`
- **Status**: Fully migrated. All internal imports updated.

## gRPC Service Definition

The protobuf-generated API (`api/neuron/v1/`) retains the Go package path
`nexus.v1` in its binary file descriptors. This is an internal technical
identifier in generated protobuf code. Changing it would require regenerating
all `.pb.go` files from the `.proto` source, which is not possible without
the protoc toolchain. The Go import path for consuming packages is now
`github.com/VivekRay19/NEURON/api/neuron/v1`.

- **Retained**: `nexus.v1` in protobuf binary descriptors (internal only)
- **Changed**: Go import path to `github.com/VivekRay19/NEURON/api/neuron/v1`

## Environment Variables

| Variable | Status | Notes |
|----------|--------|-------|
| `NEURON_AUTH_TOKEN` | Preferred | New canonical name |
| `NEXUS_AUTH_TOKEN` | Deprecated fallback | Accepted with deprecation warning |
| `NEURON_DATABASE_PATH` | Preferred | New canonical name |
| `NEXUS_DATABASE_PATH` | Deprecated fallback | Accepted silently |
| `NEURON_DATA_DIR` | Preferred | New canonical name |
| `NEXUS_DATA_DIR` | Deprecated fallback | Accepted silently |
| `NEURON_PYTHON_RUNNER` | Preferred | New canonical name |
| `NEXUS_PYTHON_RUNNER` | Deprecated fallback | Accepted silently |
| `NEURON_RUST_RUNTIME` | Preferred | New canonical name |
| `NEXUS_RUST_RUNTIME` | Deprecated fallback | Accepted silently |

When both the NEURON and NEXUS variables are set, the NEURON variable takes
precedence. A deprecation warning is logged when the NEXUS variable is used.

## Database Filename

- **Old**: `nexus.db`
- **New**: `neuron.db`
- **Status**: Default changed. Existing `nexus.db` files are not automatically
  migrated. Users can continue using `nexus.db` by setting
  `NEURON_DATABASE_PATH` or `NEXUS_DATABASE_PATH` to the existing file path.

## Data Directory

| Platform | Old | New |
|----------|-----|-----|
| Windows | `%APPDATA%\NEXUS` | `%APPDATA%\NEURON` |
| Linux/macOS | `~/.config/nexus` | `~/.config/neuron` |

Existing data directories are not automatically moved. Users can point to
existing data via `NEURON_DATA_DIR` or `NEXUS_DATA_DIR`.

## mDNS Service Name

- **Old**: `nexus-coordinator`
- **New**: `neuron-coordinator`
- **Status**: Fully migrated. Existing mDNS discoveries using the old name
  will not discover NEURON coordinators until they are updated.

## Executable Names

| Executable | Old | New |
|------------|-----|-----|
| Coordinator | `nexus-coordinator.exe` | `neuron-coordinator.exe` |
| Worker | `nexus-worker.exe` | `neuron-worker.exe` |
| CLI | `nexusctl.exe` | `nexusctl.exe` (unchanged) |
| Desktop | `nexus-desktop.exe` | `neuron-desktop.exe` |

Existing installations with old executable names will continue to function.
New builds produce the NEURON-named executables.

## Adapter Manifest IDs

| Adapter | Old ID | New ID |
|---------|--------|--------|
| Blender | `com.nexus.blender` | `com.neuron.blender` |
| FFmpeg | `com.nexus.ffmpeg` | `com.neuron.ffmpeg` |
| Python | `com.nexus.python` | `com.neuron.python` |
| Batch Text Analysis | `com.nexus.example.batch-text-analysis` | `com.neuron.example.batch-text-analysis` |

These are internal technical identifiers used for adapter registration.
Existing configurations referencing the old IDs should be updated.

## LocalStorage Keys

| Key | Old | New |
|-----|-----|-----|
| Dashboard mode | `nexus_mode` | `nexus_mode` (unchanged) |

The `nexus_mode` localStorage key is retained for backward compatibility
with existing user preferences (theme mode selection).

## TLS Certificate Subjects

| Field | Old | New |
|-------|-----|-----|
| Organization | `NEXUS Cluster` | `NEURON Cluster` |
| CommonName (CA) | `NEXUS Local CA` | `NEURON Local CA` |

Existing certificates issued under the old subjects remain valid. New
certificates use the NEURON subjects.

## URLs

| URL | Old | New |
|-----|-----|-----|
| Repository | `https://github.com/VivekRay19/NEXUS` | `https://github.com/VivekRay19/NEURON` |
| Releases | `https://github.com/VivekRay19/NEXUS/releases` | `https://github.com/VivekRay19/NEURON/releases` |

## Files Not Changed

The following files/identifiers were intentionally NOT changed:

1. **Protobuf binary descriptors** (`api/neuron/v1/*.pb.go`): Contain
   `nexus.v1` in binary-encoded file descriptors. Changing these would
   corrupt the protobuf format and require protoc regeneration.

2. **gRPC type names** (`NexusClusterClient`, `NewNexusClusterClient`, etc.):
   Generated Go type names from protobuf. Changing these would break the
   gRPC API contract.

3. **`nexusctl` CLI name**: Retained for command compatibility. The binary
   is still named `nexusctl.exe`/`nexusctl`.

4. **Package-lock.json**: May still contain `nexus-desktop` in some entries.
   This is a generated lockfile and will be regenerated on `npm install`.

## Migration Notes for Existing Users

1. **Database**: If you have an existing `nexus.db`, either:
   - Continue using it by setting `NEURON_DATABASE_PATH=./data/nexus.db`
   - Or rename it to `neuron.db` and let NEURON create the new default

2. **Data Directory**: If you have data in `%APPDATA%\NEXUS` (Windows) or
   `~/.config/nexus` (Linux/macOS), either:
   - Continue using it by setting `NEURON_DATA_DIR` to the old path
   - Or move the data to the new `NEURON`/`neuron` directory

3. **Environment Variables**: Update scripts and CI/CD to use `NEURON_*`
   variables. The `NEXUS_*` variables will continue to work with a
   deprecation warning.

4. **Executables**: Update scripts and shortcuts to reference the new
   executable names (`neuron-coordinator.exe`, `neuron-worker.exe`,
   `neuron-desktop.exe`).

## Contact

For migration assistance, open an issue at:
https://github.com/VivekRay19/NEURON/issues