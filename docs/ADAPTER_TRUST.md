# NEURON Adapter Trust & Permission Model

## Overview

This document describes the adapter trust and permission system introduced in M13. Adapters are the bridge between applications and the NEURON workload runtime, and their trust level determines what operations they can perform.

## Trust Levels

### Untrusted (Default)
- Newly registered adapters start here
- Cannot submit workloads
- Cannot access any resources
- Cannot execute any operations
- Visible in adapter catalog but marked as untrusted

### Trusted
- Explicitly approved by administrator
- Can submit workloads with granted permissions
- Can access resources per granted permissions
- Can request remote execution per grants

### System
- Built-in adapters shipped with neuron
- Full permissions (all capabilities)
- Cannot be downgraded or disabled
- Examples: batch-text-analysis, Pi, Mandelbrot

## Adapter Registration

### Manifest Validation

When an adapter registers, its manifest is validated:

```go
manifest := adapter.AdapterManifest{
    ID: "com.example.my-adapter",  // Reverse-DNS format required
    Name: "My Adapter",
    Version: "1.0.0",
    APIVersion: 1,
    Description: "Processes data from ExampleApp",
    Publisher: "Example Corp",
    SupportedOS: []string{"windows", "linux"},
    SupportedArch: []string{"amd64", "arm64"},
    SupportedWorkloadTypes: []string{"data-processing"},
    RequiredCapabilities: []string{
        adapter.CapabilityPlanning,
        adapter.CapabilityAggregation,
    },
    RequiredPermissions: []string{
        security.PermissionSubmitWorkloads,
        security.PermissionReadInputAssets,
    },
}
```

Validation rules:
- ID must be valid reverse-DNS (at least one dot, alphanumeric/dash/underscore)
- Version must be semver-compatible
- APIVersion must match coordinator's supported version
- RequiredPermissions must be subset of known permissions

### Registration Process

1. Adapter calls `coord.RegisterAdapter(adapter)` at startup
2. Coordinator validates manifest
3. Adapter stored in registry with `TrustLevelUntrusted`, `Enabled=false`
4. Administrator reviews in dashboard
5. Administrator sets trust level and grants permissions
6. Adapter can now submit workloads per permissions

## Permission System

### Permission Definitions

| Constant | String Value | Description |
|----------|--------------|-------------|
| `PermissionSubmitWorkloads` | `submit_workloads` | Submit workload requests via API |
| `PermissionReadAppMetadata` | `read_app_metadata` | Discover application metadata |
| `PermissionReadInputAssets` | `read_input_assets` | Read approved input assets from cache |
| `PermissionWriteOutputArtifacts` | `write_output_artifacts` | Write approved output artifacts |
| `PermissionRemoteExecution` | `remote_execution` | Request task execution on remote workers |
| `PermissionRequestCPU` | `request_cpu` | Request CPU cores in resource requirements |
| `PermissionRequestMemory` | `request_memory` | Request memory in resource requirements |
| `PermissionRequestGPU` | `request_gpu` | Request GPU resources |
| `PermissionExecuteExternalProcess` | `execute_external_process` | Launch approved external processes |
| `PermissionNetworkAccess` | `network_access` | Access network resources |
| `PermissionAdminOperations` | `admin_operations` | Perform administrative operations |

### Permission Declaration

Adapters declare required permissions in their manifest:

```go
RequiredPermissions: []string{
    security.PermissionSubmitWorkloads,
    security.PermissionReadInputAssets,
    security.PermissionRemoteExecution,
    security.PermissionRequestCPU,
    security.PermissionRequestMemory,
},
```

### Permission Granting

Administrators grant permissions via dashboard or CLI:

```bash
# Grant specific permissions
neuronctl adapter grant com.example.adapter submit_workloads read_input_assets

# Grant all permissions (equivalent to trusted)
neuronctl adapter grant-all com.example.adapter

# Revoke permission
neuronctl adapter revoke com.example.adapter execute_external_process
```

### Enforcement Points

Permissions are enforced at multiple layers:

1. **Workload Submission** (`/api/adapters/workloads`)
   - Checks `submit_workloads` permission
   - Validates requested resources against granted permissions

2. **Workload Planning** (Adapter's `Plan` method)
   - Adapter receives only permitted resource types
   - Resource requirements filtered to granted permissions

3. **Task Execution** (Worker executor)
   - External process launch requires `execute_external_process`
   - Resource requests validated against grants
   - Network access requires `network_access`

4. **Asset Access** (Asset cache)
   - Read access requires `read_input_assets`
   - Write access requires `write_output_artifacts`

### Example: Batch Text Analysis Adapter

```go
func NewBatchTextAnalysisAdapter() *BatchTextAnalysisAdapter {
    return &BatchTextAnalysisAdapter{
        // ... implements ApplicationAdapter
    }
}

func (a *BatchTextAnalysisAdapter) Manifest() adapter.AdapterManifest {
    return adapter.AdapterManifest{
        ID: "com.neuron.example.batch-text-analysis",
        Name: "Batch Text Analysis",
        Version: "1.0.0",
        // ...
        RequiredCapabilities: []adapter.AdapterCapability{
            adapter.CapabilityDiscovery,
            adapter.CapabilityPlanning,
            adapter.CapabilityAggregation,
        },
        RequiredPermissions: []string{
            security.PermissionSubmitWorkloads,
            security.PermissionReadInputAssets,
            security.PermissionReadAppMetadata,
            security.PermissionRemoteExecution,
            security.PermissionRequestCPU,
            security.PermissionRequestMemory,
        },
    }
}
```

This adapter requires:
- Submit workloads (core function)
- Read input assets (text files to analyze)
- Read app metadata (discover text files)
- Remote execution (distribute analysis tasks)
- Request CPU/memory (resource-aware scheduling)

## Default Permissions

### New Trusted Adapters

When an adapter is promoted to `Trusted`, it receives default permissions:
- `submit_workloads`
- `read_input_assets`
- `read_app_metadata`
- `remote_execution`
- `request_cpu`
- `request_memory`

Administrators can customize defaults:
```go
pm.SetDefaultPermissions(security.NewPermissionSet(
    security.PermissionSubmitWorkloads,
    security.PermissionReadInputAssets,
))
```

### System Adapters

Built-in adapters (`System` trust level) implicitly have all permissions but are still subject to enforcement.

## Adapter Lifecycle

```
Register â†’ Untrusted/Disabled
    â†“ Admin review
Trusted â†’ Enabled + Permissions
    â†“ Admin action
Disabled â†’ Cannot submit workloads
    â†“ Admin action
Trusted â†’ Re-enabled
    â†“ Admin action
Revoked â†’ Certificate revoked, workloads cancelled
```

## Security Considerations

### Least Privilege

- Adapters start with zero permissions
- Permissions granted explicitly by admin
- No wildcard or "all" permissions except for system adapters

### Defense in Depth

1. **Manifest validation** prevents malformed adapters
2. **Trust level** gates all operations
3. **Permission checks** at every enforcement point
4. **Resource limits** prevent DoS
4. **Audit logging** tracks all permission changes

### Adapter Isolation

- Each adapter runs in the coordinator process
- No code isolation between adapters (same Go process)
- **Future**: Out-of-process adapter execution with gRPC

## Migration from M12

M12 adapters had no permission system. Migration steps:

1. Update adapter manifest with `RequiredPermissions`
2. Register adapter (will be `Untrusted`)
3. Admin reviews and grants permissions
4. Adapter can now submit workloads

No code changes required for adapters that don't use new permissions - they just won't be able to submit workloads until permissions are granted.

## Troubleshooting

### "Adapter not trusted"
- Check trust level in dashboard
- Promote to Trusted if appropriate

### "Missing permission X"
- Check adapter's granted permissions
- Grant missing permission via dashboard

### "Workload rejected: insufficient permissions"
- Check workload's requested resources vs adapter grants
- Ensure all requested resources have corresponding permissions

### Workload stuck in VALIDATING
- Check adapter's `Validate` method
- Check permission enforcement logs

## Future Extensions

- **Scoped permissions**: Per-workload or per-tenant permissions
- **Time-limited grants**: Temporary permission elevation
- **Adapter signing**: Cryptographic verification of adapter binaries
- **Out-of-process adapters**: gRPC-based adapter execution
- **Permission inheritance**: Role-based adapter templates
