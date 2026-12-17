export namespace desktop {
	
	export class ActivityEventDTO {
	    timestamp: number;
	    type: string;
	    title: string;
	    message: string;
	    metadata?: Record<string, string>;
	
	    static createFrom(source: any = {}) {
	        return new ActivityEventDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.timestamp = source["timestamp"];
	        this.type = source["type"];
	        this.title = source["title"];
	        this.message = source["message"];
	        this.metadata = source["metadata"];
	    }
	}
	export class AdapterDTO {
	    id: string;
	    name: string;
	    version: string;
	    description: string;
	    publisher: string;
	    enabled: boolean;
	    supports_discovery: boolean;
	    supports_aggregation: boolean;
	    supports_checkpointing: boolean;
	    supported_workload_types: string[];
	    required_capabilities: string[];
	    registered_at: number;
	    trusted: boolean;
	    permissions: string[];
	
	    static createFrom(source: any = {}) {
	        return new AdapterDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.version = source["version"];
	        this.description = source["description"];
	        this.publisher = source["publisher"];
	        this.enabled = source["enabled"];
	        this.supports_discovery = source["supports_discovery"];
	        this.supports_aggregation = source["supports_aggregation"];
	        this.supports_checkpointing = source["supports_checkpointing"];
	        this.supported_workload_types = source["supported_workload_types"];
	        this.required_capabilities = source["required_capabilities"];
	        this.registered_at = source["registered_at"];
	        this.trusted = source["trusted"];
	        this.permissions = source["permissions"];
	    }
	}
	export class AdapterInfoDTO {
	    id: string;
	    name: string;
	    version: string;
	    description: string;
	    publisher: string;
	    enabled: boolean;
	    supports_discovery: boolean;
	    supports_aggregation: boolean;
	    supports_checkpointing: boolean;
	    supported_workload_types: string[];
	    required_capabilities: string[];
	    trusted: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AdapterInfoDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.version = source["version"];
	        this.description = source["description"];
	        this.publisher = source["publisher"];
	        this.enabled = source["enabled"];
	        this.supports_discovery = source["supports_discovery"];
	        this.supports_aggregation = source["supports_aggregation"];
	        this.supports_checkpointing = source["supports_checkpointing"];
	        this.supported_workload_types = source["supported_workload_types"];
	        this.required_capabilities = source["required_capabilities"];
	        this.trusted = source["trusted"];
	    }
	}
	export class AdapterMatchDTO {
	    adapter_id: string;
	    adapter_name: string;
	    adapter_version: string;
	    trusted: boolean;
	    compatible: boolean;
	    required_caps: string[];
	    available_caps: string[];
	    match_confidence: number;
	    match_reason: string;
	
	    static createFrom(source: any = {}) {
	        return new AdapterMatchDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.adapter_id = source["adapter_id"];
	        this.adapter_name = source["adapter_name"];
	        this.adapter_version = source["adapter_version"];
	        this.trusted = source["trusted"];
	        this.compatible = source["compatible"];
	        this.required_caps = source["required_caps"];
	        this.available_caps = source["available_caps"];
	        this.match_confidence = source["match_confidence"];
	        this.match_reason = source["match_reason"];
	    }
	}
	export class AggregationDetailsDTO {
	    scheme: string;
	    aggregation_time_ms: number;
	    intermediate_size_mb: number;
	    final_output_size_mb: number;
	    requires_coordinator: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AggregationDetailsDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.scheme = source["scheme"];
	        this.aggregation_time_ms = source["aggregation_time_ms"];
	        this.intermediate_size_mb = source["intermediate_size_mb"];
	        this.final_output_size_mb = source["final_output_size_mb"];
	        this.requires_coordinator = source["requires_coordinator"];
	    }
	}
	export class AppSettingsDTO {
	    theme: string;
	    start_minimized: boolean;
	    auto_start: boolean;
	    close_to_tray: boolean;
	    notifications: boolean;
	    check_updates: boolean;
	    update_channel: string;
	    host_worker_enabled: boolean;
	    host_worker_slots: number;
	    host_worker_task_types: string;
	    host_worker_cpu_percent: number;
	    require_mtls: boolean;
	    insecure_dev_mode: boolean;
	
	    static createFrom(source: any = {}) {
	        return new AppSettingsDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.theme = source["theme"];
	        this.start_minimized = source["start_minimized"];
	        this.auto_start = source["auto_start"];
	        this.close_to_tray = source["close_to_tray"];
	        this.notifications = source["notifications"];
	        this.check_updates = source["check_updates"];
	        this.update_channel = source["update_channel"];
	        this.host_worker_enabled = source["host_worker_enabled"];
	        this.host_worker_slots = source["host_worker_slots"];
	        this.host_worker_task_types = source["host_worker_task_types"];
	        this.host_worker_cpu_percent = source["host_worker_cpu_percent"];
	        this.require_mtls = source["require_mtls"];
	        this.insecure_dev_mode = source["insecure_dev_mode"];
	    }
	}
	export class AuditEventDTO {
	    timestamp: number;
	    level: string;
	    component: string;
	    action: string;
	    actor: string;
	    target: string;
	    result: string;
	    details?: string;
	
	    static createFrom(source: any = {}) {
	        return new AuditEventDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.timestamp = source["timestamp"];
	        this.level = source["level"];
	        this.component = source["component"];
	        this.action = source["action"];
	        this.actor = source["actor"];
	        this.target = source["target"];
	        this.result = source["result"];
	        this.details = source["details"];
	    }
	}
	export class ClusterCapacityDTO {
	    total_workers: number;
	    online_workers: number;
	    total_cpu_cores: number;
	    available_cpu_cores: number;
	    total_memory_mb: number;
	    available_memory_mb: number;
	    total_disk_mb: number;
	    available_disk_mb: number;
	    total_gpus: number;
	    total_gpu_vram_mb: number;
	    available_gpu_vram_mb: number;
	    total_slots: number;
	    available_slots: number;
	    workload_type_capacity: Record<string, number>;
	    by_os: Record<string, number>;
	    by_arch: Record<string, number>;
	    last_updated: string;
	
	    static createFrom(source: any = {}) {
	        return new ClusterCapacityDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.total_workers = source["total_workers"];
	        this.online_workers = source["online_workers"];
	        this.total_cpu_cores = source["total_cpu_cores"];
	        this.available_cpu_cores = source["available_cpu_cores"];
	        this.total_memory_mb = source["total_memory_mb"];
	        this.available_memory_mb = source["available_memory_mb"];
	        this.total_disk_mb = source["total_disk_mb"];
	        this.available_disk_mb = source["available_disk_mb"];
	        this.total_gpus = source["total_gpus"];
	        this.total_gpu_vram_mb = source["total_gpu_vram_mb"];
	        this.available_gpu_vram_mb = source["available_gpu_vram_mb"];
	        this.total_slots = source["total_slots"];
	        this.available_slots = source["available_slots"];
	        this.workload_type_capacity = source["workload_type_capacity"];
	        this.by_os = source["by_os"];
	        this.by_arch = source["by_arch"];
	        this.last_updated = source["last_updated"];
	    }
	}
	export class ClusterStatusDTO {
	    cluster_name: string;
	    coordinator_state: string;
	    online_workers: number;
	    offline_workers: number;
	    total_slots: number;
	    available_slots: number;
	    active_jobs: number;
	    completed_jobs: number;
	    failed_jobs: number;
	    version: string;
	    uptime_seconds: number;
	    security_enabled: boolean;
	    host_worker_running: boolean;
	
	    static createFrom(source: any = {}) {
	        return new ClusterStatusDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cluster_name = source["cluster_name"];
	        this.coordinator_state = source["coordinator_state"];
	        this.online_workers = source["online_workers"];
	        this.offline_workers = source["offline_workers"];
	        this.total_slots = source["total_slots"];
	        this.available_slots = source["available_slots"];
	        this.active_jobs = source["active_jobs"];
	        this.completed_jobs = source["completed_jobs"];
	        this.failed_jobs = source["failed_jobs"];
	        this.version = source["version"];
	        this.uptime_seconds = source["uptime_seconds"];
	        this.security_enabled = source["security_enabled"];
	        this.host_worker_running = source["host_worker_running"];
	    }
	}
	export class ConfidenceFactorDTO {
	    name: string;
	    value: number;
	    weight: number;
	    description: string;
	
	    static createFrom(source: any = {}) {
	        return new ConfidenceFactorDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.value = source["value"];
	        this.weight = source["weight"];
	        this.description = source["description"];
	    }
	}
	export class PartitioningDetailsDTO {
	    scheme: string;
	    partition_count: number;
	    partition_size_bytes: number;
	    partition_overhead_ms: number;
	    dependencies: string[];
	    requires_shuffle: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PartitioningDetailsDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.scheme = source["scheme"];
	        this.partition_count = source["partition_count"];
	        this.partition_size_bytes = source["partition_size_bytes"];
	        this.partition_overhead_ms = source["partition_overhead_ms"];
	        this.dependencies = source["dependencies"];
	        this.requires_shuffle = source["requires_shuffle"];
	    }
	}
	export class ResourceRequirementsDTO {
	    cpu_cores: number;
	    memory_bytes: number;
	    disk_bytes: number;
	    gpu_count: number;
	    preferred_cpu_cores: number;
	    preferred_memory_bytes: number;
	    preferred_disk_bytes: number;
	    os: string;
	    arch: string;
	    tags: string[];
	
	    static createFrom(source: any = {}) {
	        return new ResourceRequirementsDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cpu_cores = source["cpu_cores"];
	        this.memory_bytes = source["memory_bytes"];
	        this.disk_bytes = source["disk_bytes"];
	        this.gpu_count = source["gpu_count"];
	        this.preferred_cpu_cores = source["preferred_cpu_cores"];
	        this.preferred_memory_bytes = source["preferred_memory_bytes"];
	        this.preferred_disk_bytes = source["preferred_disk_bytes"];
	        this.os = source["os"];
	        this.arch = source["arch"];
	        this.tags = source["tags"];
	    }
	}
	export class OutputInfoDTO {
	    partition_id: string;
	    scheme: string;
	    expected_size_mb: number;
	    format: string;
	    requires_merge: boolean;
	
	    static createFrom(source: any = {}) {
	        return new OutputInfoDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.partition_id = source["partition_id"];
	        this.scheme = source["scheme"];
	        this.expected_size_mb = source["expected_size_mb"];
	        this.format = source["format"];
	        this.requires_merge = source["requires_merge"];
	    }
	}
	export class PartitionInfoDTO {
	    partition_id: string;
	    scheme: string;
	    start_offset: number;
	    end_offset: number;
	    size_bytes: number;
	    metadata: Record<string, string>;
	    requires_shuffle: boolean;
	
	    static createFrom(source: any = {}) {
	        return new PartitionInfoDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.partition_id = source["partition_id"];
	        this.scheme = source["scheme"];
	        this.start_offset = source["start_offset"];
	        this.end_offset = source["end_offset"];
	        this.size_bytes = source["size_bytes"];
	        this.metadata = source["metadata"];
	        this.requires_shuffle = source["requires_shuffle"];
	    }
	}
	export class DecompositionTaskDTO {
	    task_id: string;
	    input_partition: PartitionInfoDTO;
	    output_expectation: OutputInfoDTO;
	    required_resources: ResourceRequirementsDTO;
	    dependencies: string[];
	    retryable: boolean;
	    checkpointable: boolean;
	    estimated_duration_sec: number;
	    priority: number;
	
	    static createFrom(source: any = {}) {
	        return new DecompositionTaskDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.task_id = source["task_id"];
	        this.input_partition = this.convertValues(source["input_partition"], PartitionInfoDTO);
	        this.output_expectation = this.convertValues(source["output_expectation"], OutputInfoDTO);
	        this.required_resources = this.convertValues(source["required_resources"], ResourceRequirementsDTO);
	        this.dependencies = source["dependencies"];
	        this.retryable = source["retryable"];
	        this.checkpointable = source["checkpointable"];
	        this.estimated_duration_sec = source["estimated_duration_sec"];
	        this.priority = source["priority"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DecompositionPlanDTO {
	    supported: boolean;
	    strategies: string[];
	    selected_strategy: string;
	    task_count: number;
	    independence_level: number;
	    input_partitioning: string;
	    output_aggregation: string;
	    retry_safe: boolean;
	    checkpointable: boolean;
	    deterministic_aggregation: boolean;
	    estimated_overhead: number;
	    estimated_task_count: number;
	    tasks: DecompositionTaskDTO[];
	    input_partitioning_details: PartitioningDetailsDTO;
	    output_aggregation_details: AggregationDetailsDTO;
	    constraints: string[];
	    assumptions: string[];
	    generated_at: string;
	
	    static createFrom(source: any = {}) {
	        return new DecompositionPlanDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.supported = source["supported"];
	        this.strategies = source["strategies"];
	        this.selected_strategy = source["selected_strategy"];
	        this.task_count = source["task_count"];
	        this.independence_level = source["independence_level"];
	        this.input_partitioning = source["input_partitioning"];
	        this.output_aggregation = source["output_aggregation"];
	        this.retry_safe = source["retry_safe"];
	        this.checkpointable = source["checkpointable"];
	        this.deterministic_aggregation = source["deterministic_aggregation"];
	        this.estimated_overhead = source["estimated_overhead"];
	        this.estimated_task_count = source["estimated_task_count"];
	        this.tasks = this.convertValues(source["tasks"], DecompositionTaskDTO);
	        this.input_partitioning_details = this.convertValues(source["input_partitioning_details"], PartitioningDetailsDTO);
	        this.output_aggregation_details = this.convertValues(source["output_aggregation_details"], AggregationDetailsDTO);
	        this.constraints = source["constraints"];
	        this.assumptions = source["assumptions"];
	        this.generated_at = source["generated_at"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class DiscoveredProcessDTO {
	    pid: number;
	    name: string;
	    exe_path: string;
	    cmd_line: string;
	    ppid: number;
	    cpu_percent: number;
	    memory_percent: number;
	    create_time: number;
	    status: string;
	    username: string;
	    priority: number;
	    num_threads: number;
	
	    static createFrom(source: any = {}) {
	        return new DiscoveredProcessDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.pid = source["pid"];
	        this.name = source["name"];
	        this.exe_path = source["exe_path"];
	        this.cmd_line = source["cmd_line"];
	        this.ppid = source["ppid"];
	        this.cpu_percent = source["cpu_percent"];
	        this.memory_percent = source["memory_percent"];
	        this.create_time = source["create_time"];
	        this.status = source["status"];
	        this.username = source["username"];
	        this.priority = source["priority"];
	        this.num_threads = source["num_threads"];
	    }
	}
	export class OffloadBenefitsDTO {
	    estimated_speedup: number;
	    estimated_time_saved_sec: number;
	    local_resource_freed: string;
	    cost_estimate: number;
	    confidence: number;
	
	    static createFrom(source: any = {}) {
	        return new OffloadBenefitsDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.estimated_speedup = source["estimated_speedup"];
	        this.estimated_time_saved_sec = source["estimated_time_saved_sec"];
	        this.local_resource_freed = source["local_resource_freed"];
	        this.cost_estimate = source["cost_estimate"];
	        this.confidence = source["confidence"];
	    }
	}
	export class ResourceEstimateDTO {
	    estimated_cpu_percent: number;
	    estimated_memory_mb: number;
	    estimated_gpu_memory_mb: number;
	    estimated_disk_mb: number;
	    estimated_network_mbps: number;
	    estimated_duration_sec: number;
	    parallelizability: number;
	    checkpointable: boolean;
	    preferred_worker_count: number;
	
	    static createFrom(source: any = {}) {
	        return new ResourceEstimateDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.estimated_cpu_percent = source["estimated_cpu_percent"];
	        this.estimated_memory_mb = source["estimated_memory_mb"];
	        this.estimated_gpu_memory_mb = source["estimated_gpu_memory_mb"];
	        this.estimated_disk_mb = source["estimated_disk_mb"];
	        this.estimated_network_mbps = source["estimated_network_mbps"];
	        this.estimated_duration_sec = source["estimated_duration_sec"];
	        this.parallelizability = source["parallelizability"];
	        this.checkpointable = source["checkpointable"];
	        this.preferred_worker_count = source["preferred_worker_count"];
	    }
	}
	export class WorkloadAssessmentDTO {
	    application_id: string;
	    application_name: string;
	    category: string;
	    workload_potential: string;
	    confidence: number;
	    recommended_adapters: AdapterInfoDTO[];
	    resource_estimate?: ResourceEstimateDTO;
	    offload_benefits?: OffloadBenefitsDTO;
	    constraints: string[];
	    assessed_at: string;
	
	    static createFrom(source: any = {}) {
	        return new WorkloadAssessmentDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.application_id = source["application_id"];
	        this.application_name = source["application_name"];
	        this.category = source["category"];
	        this.workload_potential = source["workload_potential"];
	        this.confidence = source["confidence"];
	        this.recommended_adapters = this.convertValues(source["recommended_adapters"], AdapterInfoDTO);
	        this.resource_estimate = this.convertValues(source["resource_estimate"], ResourceEstimateDTO);
	        this.offload_benefits = this.convertValues(source["offload_benefits"], OffloadBenefitsDTO);
	        this.constraints = source["constraints"];
	        this.assessed_at = source["assessed_at"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DiscoveredApplicationDTO {
	    id: string;
	    name: string;
	    display_name: string;
	    category: string;
	    executable_path: string;
	    category_label: string;
	    workload_potential: string;
	    adapter_match?: AdapterMatchDTO;
	    process_count: number;
	    cpu_percent: number;
	    memory_percent: number;
	    last_seen: string;
	    assessment?: WorkloadAssessmentDTO;
	    processes?: DiscoveredProcessDTO[];
	    compatible_adapters?: AdapterInfoDTO[];
	
	    static createFrom(source: any = {}) {
	        return new DiscoveredApplicationDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.display_name = source["display_name"];
	        this.category = source["category"];
	        this.executable_path = source["executable_path"];
	        this.category_label = source["category_label"];
	        this.workload_potential = source["workload_potential"];
	        this.adapter_match = this.convertValues(source["adapter_match"], AdapterMatchDTO);
	        this.process_count = source["process_count"];
	        this.cpu_percent = source["cpu_percent"];
	        this.memory_percent = source["memory_percent"];
	        this.last_seen = source["last_seen"];
	        this.assessment = this.convertValues(source["assessment"], WorkloadAssessmentDTO);
	        this.processes = this.convertValues(source["processes"], DiscoveredProcessDTO);
	        this.compatible_adapters = this.convertValues(source["compatible_adapters"], AdapterInfoDTO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DiscoveredCoordinatorDTO {
	    id: string;
	    name: string;
	    address: string;
	    port: number;
	    metadata: Record<string, string>;
	    last_seen: string;
	
	    static createFrom(source: any = {}) {
	        return new DiscoveredCoordinatorDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.name = source["name"];
	        this.address = source["address"];
	        this.port = source["port"];
	        this.metadata = source["metadata"];
	        this.last_seen = source["last_seen"];
	    }
	}
	
	export class DiscoveryConfigDTO {
	    refresh_interval: string;
	    enabled_categories: string[];
	    min_cpu_percent: number;
	    min_memory_percent: number;
	    include_system_procs: boolean;
	    enable_adapter_match: boolean;
	
	    static createFrom(source: any = {}) {
	        return new DiscoveryConfigDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.refresh_interval = source["refresh_interval"];
	        this.enabled_categories = source["enabled_categories"];
	        this.min_cpu_percent = source["min_cpu_percent"];
	        this.min_memory_percent = source["min_memory_percent"];
	        this.include_system_procs = source["include_system_procs"];
	        this.enable_adapter_match = source["enable_adapter_match"];
	    }
	}
	export class DiscoveryStatusDTO {
	    started: boolean;
	    started_at?: string;
	    uptime: string;
	    config: DiscoveryConfigDTO;
	    // Go type: struct { ProcessCount int "json:\"process_count\""; AppCount int "json:\"app_count\""; LastScan string "json:\"last_scan\""; ScanCount int64 "json:\"scan_count\"" }
	    process_discovery: any;
	    // Go type: struct { TotalApplications int "json:\"total_applications\""; ByCategory map[string]int "json:\"by_category\""; WithAdapters int "json:\"with_adapters\""; TotalProcessRecords int "json:\"total_process_records\""; LastScan string "json:\"last_scan,omitempty\"" }
	    app_registry: any;
	    // Go type: struct { TotalAssessments int "json:\"total_assessments\""; ReadyToOffload int "json:\"ready_to_offload\""; PotentialOffload int "json:\"potential_offload\"" }
	    workload_intelligence: any;
	
	    static createFrom(source: any = {}) {
	        return new DiscoveryStatusDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.started = source["started"];
	        this.started_at = source["started_at"];
	        this.uptime = source["uptime"];
	        this.config = this.convertValues(source["config"], DiscoveryConfigDTO);
	        this.process_discovery = this.convertValues(source["process_discovery"], Object);
	        this.app_registry = this.convertValues(source["app_registry"], Object);
	        this.workload_intelligence = this.convertValues(source["workload_intelligence"], Object);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DistributionActivityDTO {
	    timestamp: number;
	    kind: string;
	    severity: string;
	    message: string;
	
	    static createFrom(source: any = {}) {
	        return new DistributionActivityDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.timestamp = source["timestamp"];
	        this.kind = source["kind"];
	        this.severity = source["severity"];
	        this.message = source["message"];
	    }
	}
	export class NetworkCheckResultDTO {
	    passed: boolean;
	    estimated_transfer_mb: number;
	    estimated_latency_ms: number;
	    transfer_cost_score: number;
	
	    static createFrom(source: any = {}) {
	        return new NetworkCheckResultDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.passed = source["passed"];
	        this.estimated_transfer_mb = source["estimated_transfer_mb"];
	        this.estimated_latency_ms = source["estimated_latency_ms"];
	        this.transfer_cost_score = source["transfer_cost_score"];
	    }
	}
	export class HostProtectionStatusDTO {
	    cpu_pressure: boolean;
	    memory_pressure: boolean;
	    gpu_pressure: boolean;
	    foreground_app: string;
	    throttle_level: number;
	
	    static createFrom(source: any = {}) {
	        return new HostProtectionStatusDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cpu_pressure = source["cpu_pressure"];
	        this.memory_pressure = source["memory_pressure"];
	        this.gpu_pressure = source["gpu_pressure"];
	        this.foreground_app = source["foreground_app"];
	        this.throttle_level = source["throttle_level"];
	    }
	}
	export class ResourceCheckResultDTO {
	    passed: boolean;
	    available: ResourceAllocationDTO;
	    required: ResourceAllocationDTO;
	    host_protection: HostProtectionStatusDTO;
	
	    static createFrom(source: any = {}) {
	        return new ResourceCheckResultDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.passed = source["passed"];
	        this.available = this.convertValues(source["available"], ResourceAllocationDTO);
	        this.required = this.convertValues(source["required"], ResourceAllocationDTO);
	        this.host_protection = this.convertValues(source["host_protection"], HostProtectionStatusDTO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class UncertaintyFactorDTO {
	    name: string;
	    impact: number;
	    description: string;
	
	    static createFrom(source: any = {}) {
	        return new UncertaintyFactorDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.impact = source["impact"];
	        this.description = source["description"];
	    }
	}
	export class UncertaintyDTO {
	    lower_bound: number;
	    upper_bound: number;
	    confidence: number;
	    distribution: string;
	    factors: UncertaintyFactorDTO[];
	
	    static createFrom(source: any = {}) {
	        return new UncertaintyDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.lower_bound = source["lower_bound"];
	        this.upper_bound = source["upper_bound"];
	        this.confidence = source["confidence"];
	        this.distribution = source["distribution"];
	        this.factors = this.convertValues(source["factors"], UncertaintyFactorDTO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class OffloadBenefitEstimateDTO {
	    application_id: string;
	    application_name: string;
	    workload_type: string;
	    local_execution_time_sec: number;
	    local_execution_uncertainty: UncertaintyDTO;
	    local_execution_source: string;
	    distributed_execution_time_sec: number;
	    distributed_uncertainty: UncertaintyDTO;
	    distributed_source: string;
	    estimated_speedup: number;
	    speedup_uncertainty: UncertaintyDTO;
	    estimated_time_saved_sec: number;
	    time_saved_uncertainty: UncertaintyDTO;
	    communication_overhead_sec: number;
	    scheduling_overhead_sec: number;
	    serialization_overhead_sec: number;
	    total_overhead_sec: number;
	    overhead_uncertainty: UncertaintyDTO;
	    break_even_task_count: number;
	    break_even_data_size_mb: number;
	    break_even_confidence: number;
	    local_cpu_freed_percent: number;
	    local_memory_freed_percent: number;
	    local_gpu_freed_percent: number;
	    estimated_cost_usd: number;
	    cost_uncertainty: UncertaintyDTO;
	    overall_confidence: number;
	    confidence_factors: ConfidenceFactorDTO[];
	    generated_at: string;
	    valid_until: string;
	    estimator_version: string;
	    benefit_classification: string;
	
	    static createFrom(source: any = {}) {
	        return new OffloadBenefitEstimateDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.application_id = source["application_id"];
	        this.application_name = source["application_name"];
	        this.workload_type = source["workload_type"];
	        this.local_execution_time_sec = source["local_execution_time_sec"];
	        this.local_execution_uncertainty = this.convertValues(source["local_execution_uncertainty"], UncertaintyDTO);
	        this.local_execution_source = source["local_execution_source"];
	        this.distributed_execution_time_sec = source["distributed_execution_time_sec"];
	        this.distributed_uncertainty = this.convertValues(source["distributed_uncertainty"], UncertaintyDTO);
	        this.distributed_source = source["distributed_source"];
	        this.estimated_speedup = source["estimated_speedup"];
	        this.speedup_uncertainty = this.convertValues(source["speedup_uncertainty"], UncertaintyDTO);
	        this.estimated_time_saved_sec = source["estimated_time_saved_sec"];
	        this.time_saved_uncertainty = this.convertValues(source["time_saved_uncertainty"], UncertaintyDTO);
	        this.communication_overhead_sec = source["communication_overhead_sec"];
	        this.scheduling_overhead_sec = source["scheduling_overhead_sec"];
	        this.serialization_overhead_sec = source["serialization_overhead_sec"];
	        this.total_overhead_sec = source["total_overhead_sec"];
	        this.overhead_uncertainty = this.convertValues(source["overhead_uncertainty"], UncertaintyDTO);
	        this.break_even_task_count = source["break_even_task_count"];
	        this.break_even_data_size_mb = source["break_even_data_size_mb"];
	        this.break_even_confidence = source["break_even_confidence"];
	        this.local_cpu_freed_percent = source["local_cpu_freed_percent"];
	        this.local_memory_freed_percent = source["local_memory_freed_percent"];
	        this.local_gpu_freed_percent = source["local_gpu_freed_percent"];
	        this.estimated_cost_usd = source["estimated_cost_usd"];
	        this.cost_uncertainty = this.convertValues(source["cost_uncertainty"], UncertaintyDTO);
	        this.overall_confidence = source["overall_confidence"];
	        this.confidence_factors = this.convertValues(source["confidence_factors"], ConfidenceFactorDTO);
	        this.generated_at = source["generated_at"];
	        this.valid_until = source["valid_until"];
	        this.estimator_version = source["estimator_version"];
	        this.benefit_classification = source["benefit_classification"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RuntimeCompatibilityDTO {
	    compatible: boolean;
	    application_os: string;
	    worker_os: string[];
	    application_arch: string;
	    worker_arch: string[];
	    runtime_version: string;
	    required_runtime: string;
	    missing_runtimes: string[];
	    container_support: boolean;
	    details: string[];
	
	    static createFrom(source: any = {}) {
	        return new RuntimeCompatibilityDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.compatible = source["compatible"];
	        this.application_os = source["application_os"];
	        this.worker_os = source["worker_os"];
	        this.application_arch = source["application_arch"];
	        this.worker_arch = source["worker_arch"];
	        this.runtime_version = source["runtime_version"];
	        this.required_runtime = source["required_runtime"];
	        this.missing_runtimes = source["missing_runtimes"];
	        this.container_support = source["container_support"];
	        this.details = source["details"];
	    }
	}
	export class VersionCompatibilityDTO {
	    compatible: boolean;
	    application_ver: string;
	    adapter_ver: string;
	    min_adapter_ver: string;
	    max_adapter_ver: string;
	    details: string;
	
	    static createFrom(source: any = {}) {
	        return new VersionCompatibilityDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.compatible = source["compatible"];
	        this.application_ver = source["application_ver"];
	        this.adapter_ver = source["adapter_ver"];
	        this.min_adapter_ver = source["min_adapter_ver"];
	        this.max_adapter_ver = source["max_adapter_ver"];
	        this.details = source["details"];
	    }
	}
	export class SecurityCompatibilityDTO {
	    compatible: boolean;
	    required_trust: string;
	    adapter_trust: string;
	    permission_gaps: string[];
	    policy_violations: string[];
	    isolation_gap: boolean;
	    details: string[];
	
	    static createFrom(source: any = {}) {
	        return new SecurityCompatibilityDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.compatible = source["compatible"];
	        this.required_trust = source["required_trust"];
	        this.adapter_trust = source["adapter_trust"];
	        this.permission_gaps = source["permission_gaps"];
	        this.policy_violations = source["policy_violations"];
	        this.isolation_gap = source["isolation_gap"];
	        this.details = source["details"];
	    }
	}
	export class WorkerResourceMatchDTO {
	    worker_id: string;
	    hostname: string;
	    available: ResourceRequirementsDTO;
	    matched: boolean;
	    utilization_pct: number;
	    missing_resources: string[];
	    gpu_available: boolean;
	
	    static createFrom(source: any = {}) {
	        return new WorkerResourceMatchDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.worker_id = source["worker_id"];
	        this.hostname = source["hostname"];
	        this.available = this.convertValues(source["available"], ResourceRequirementsDTO);
	        this.matched = source["matched"];
	        this.utilization_pct = source["utilization_pct"];
	        this.missing_resources = source["missing_resources"];
	        this.gpu_available = source["gpu_available"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class ResourceCompatibilityDTO {
	    compatible: boolean;
	    worker_matches: WorkerResourceMatchDTO[];
	    total_available: ResourceRequirementsDTO;
	    required: ResourceRequirementsDTO;
	    shortfall: ResourceRequirementsDTO;
	    utilization_pct: number;
	    bottleneck: string;
	
	    static createFrom(source: any = {}) {
	        return new ResourceCompatibilityDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.compatible = source["compatible"];
	        this.worker_matches = this.convertValues(source["worker_matches"], WorkerResourceMatchDTO);
	        this.total_available = this.convertValues(source["total_available"], ResourceRequirementsDTO);
	        this.required = this.convertValues(source["required"], ResourceRequirementsDTO);
	        this.shortfall = this.convertValues(source["shortfall"], ResourceRequirementsDTO);
	        this.utilization_pct = source["utilization_pct"];
	        this.bottleneck = source["bottleneck"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class RequirementValidationDTO {
	    requirement: string;
	    category: string;
	    satisfied: boolean;
	    required: string;
	    available: string;
	    details: string;
	    severity: string;
	
	    static createFrom(source: any = {}) {
	        return new RequirementValidationDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.requirement = source["requirement"];
	        this.category = source["category"];
	        this.satisfied = source["satisfied"];
	        this.required = source["required"];
	        this.available = source["available"];
	        this.details = source["details"];
	        this.severity = source["severity"];
	    }
	}
	export class WorkloadCompatibilityDTO {
	    application_id: string;
	    application_name: string;
	    adapter_id: string;
	    adapter_name: string;
	    workload_type: string;
	    outcome: string;
	    requirement_checks: RequirementValidationDTO[];
	    decomposition?: DecompositionPlanDTO;
	    resource_compatibility: ResourceCompatibilityDTO;
	    security_compatibility: SecurityCompatibilityDTO;
	    version_compatibility: VersionCompatibilityDTO;
	    runtime_compatibility: RuntimeCompatibilityDTO;
	    overall_confidence: number;
	    assessed_at: string;
	    constraints: string[];
	    recommendations: string[];
	
	    static createFrom(source: any = {}) {
	        return new WorkloadCompatibilityDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.application_id = source["application_id"];
	        this.application_name = source["application_name"];
	        this.adapter_id = source["adapter_id"];
	        this.adapter_name = source["adapter_name"];
	        this.workload_type = source["workload_type"];
	        this.outcome = source["outcome"];
	        this.requirement_checks = this.convertValues(source["requirement_checks"], RequirementValidationDTO);
	        this.decomposition = this.convertValues(source["decomposition"], DecompositionPlanDTO);
	        this.resource_compatibility = this.convertValues(source["resource_compatibility"], ResourceCompatibilityDTO);
	        this.security_compatibility = this.convertValues(source["security_compatibility"], SecurityCompatibilityDTO);
	        this.version_compatibility = this.convertValues(source["version_compatibility"], VersionCompatibilityDTO);
	        this.runtime_compatibility = this.convertValues(source["runtime_compatibility"], RuntimeCompatibilityDTO);
	        this.overall_confidence = source["overall_confidence"];
	        this.assessed_at = source["assessed_at"];
	        this.constraints = source["constraints"];
	        this.recommendations = source["recommendations"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class NetworkConstraintsDTO {
	    max_latency_ms: number;
	    min_bandwidth_mbps: number;
	    allowed_worker_ids: string[];
	    excluded_worker_ids: string[];
	
	    static createFrom(source: any = {}) {
	        return new NetworkConstraintsDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.max_latency_ms = source["max_latency_ms"];
	        this.min_bandwidth_mbps = source["min_bandwidth_mbps"];
	        this.allowed_worker_ids = source["allowed_worker_ids"];
	        this.excluded_worker_ids = source["excluded_worker_ids"];
	    }
	}
	export class ResourceAllocationDTO {
	    cpu_percent: number;
	    memory_mb: number;
	    disk_mb: number;
	    gpu_count: number;
	    max_concurrent_tasks: number;
	
	    static createFrom(source: any = {}) {
	        return new ResourceAllocationDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cpu_percent = source["cpu_percent"];
	        this.memory_mb = source["memory_mb"];
	        this.disk_mb = source["disk_mb"];
	        this.gpu_count = source["gpu_count"];
	        this.max_concurrent_tasks = source["max_concurrent_tasks"];
	    }
	}
	export class DistributionPolicyDTO {
	    application_id: string;
	    mode: string;
	    enabled: boolean;
	    require_approval: boolean;
	    allowed_workload_types: string[];
	    approved_adapter_ids: string[];
	    min_compatibility_confidence: number;
	    min_benefit_threshold: number;
	    max_resource_allocation: ResourceAllocationDTO;
	    network_constraints: NetworkConstraintsDTO;
	    local_execution_preference: boolean;
	    priority: number;
	    created_at: string;
	    updated_at: string;
	
	    static createFrom(source: any = {}) {
	        return new DistributionPolicyDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.application_id = source["application_id"];
	        this.mode = source["mode"];
	        this.enabled = source["enabled"];
	        this.require_approval = source["require_approval"];
	        this.allowed_workload_types = source["allowed_workload_types"];
	        this.approved_adapter_ids = source["approved_adapter_ids"];
	        this.min_compatibility_confidence = source["min_compatibility_confidence"];
	        this.min_benefit_threshold = source["min_benefit_threshold"];
	        this.max_resource_allocation = this.convertValues(source["max_resource_allocation"], ResourceAllocationDTO);
	        this.network_constraints = this.convertValues(source["network_constraints"], NetworkConstraintsDTO);
	        this.local_execution_preference = source["local_execution_preference"];
	        this.priority = source["priority"];
	        this.created_at = source["created_at"];
	        this.updated_at = source["updated_at"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class DistributionDecisionDTO {
	    application_id: string;
	    allowed: boolean;
	    effective_mode: string;
	    policy_applied?: DistributionPolicyDTO;
	    compat_result?: WorkloadCompatibilityDTO;
	    benefit_estimate?: OffloadBenefitEstimateDTO;
	    resource_check: ResourceCheckResultDTO;
	    network_check: NetworkCheckResultDTO;
	    requires_approval: boolean;
	    explanation: string;
	    constraints: string[];
	    evaluated_at: string;
	
	    static createFrom(source: any = {}) {
	        return new DistributionDecisionDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.application_id = source["application_id"];
	        this.allowed = source["allowed"];
	        this.effective_mode = source["effective_mode"];
	        this.policy_applied = this.convertValues(source["policy_applied"], DistributionPolicyDTO);
	        this.compat_result = this.convertValues(source["compat_result"], WorkloadCompatibilityDTO);
	        this.benefit_estimate = this.convertValues(source["benefit_estimate"], OffloadBenefitEstimateDTO);
	        this.resource_check = this.convertValues(source["resource_check"], ResourceCheckResultDTO);
	        this.network_check = this.convertValues(source["network_check"], NetworkCheckResultDTO);
	        this.requires_approval = source["requires_approval"];
	        this.explanation = source["explanation"];
	        this.constraints = source["constraints"];
	        this.evaluated_at = source["evaluated_at"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	export class ExecutionConstraintsDTO {
	    max_cpu_cores?: number;
	    max_memory_mb?: number;
	    max_disk_mb?: number;
	    max_gpu_count?: number;
	    required_os?: string;
	    required_arch?: string;
	    allowed_workers?: string[];
	    required_tags?: string[];
	
	    static createFrom(source: any = {}) {
	        return new ExecutionConstraintsDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.max_cpu_cores = source["max_cpu_cores"];
	        this.max_memory_mb = source["max_memory_mb"];
	        this.max_disk_mb = source["max_disk_mb"];
	        this.max_gpu_count = source["max_gpu_count"];
	        this.required_os = source["required_os"];
	        this.required_arch = source["required_arch"];
	        this.allowed_workers = source["allowed_workers"];
	        this.required_tags = source["required_tags"];
	    }
	}
	export class GPUInfoDTO {
	    device_id: number;
	    name: string;
	    vram_mb: number;
	    compute_capability: string;
	    driver_version: string;
	    cuda_version: string;
	    utilization_pct: number;
	
	    static createFrom(source: any = {}) {
	        return new GPUInfoDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.device_id = source["device_id"];
	        this.name = source["name"];
	        this.vram_mb = source["vram_mb"];
	        this.compute_capability = source["compute_capability"];
	        this.driver_version = source["driver_version"];
	        this.cuda_version = source["cuda_version"];
	        this.utilization_pct = source["utilization_pct"];
	    }
	}
	
	export class HostResourceProtectionDTO {
	    reserved_cpu_percent: number;
	    reserved_memory_mb: number;
	    reserved_gpu_mb: number;
	    max_background_cpu_percent: number;
	    max_background_memory_percent: number;
	    current_status: HostProtectionStatusDTO;
	    current_cpu_percent: number;
	    current_memory_percent: number;
	    current_gpu_percent: number;
	    total_memory_mb: number;
	    num_cpu: number;
	
	    static createFrom(source: any = {}) {
	        return new HostResourceProtectionDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.reserved_cpu_percent = source["reserved_cpu_percent"];
	        this.reserved_memory_mb = source["reserved_memory_mb"];
	        this.reserved_gpu_mb = source["reserved_gpu_mb"];
	        this.max_background_cpu_percent = source["max_background_cpu_percent"];
	        this.max_background_memory_percent = source["max_background_memory_percent"];
	        this.current_status = this.convertValues(source["current_status"], HostProtectionStatusDTO);
	        this.current_cpu_percent = source["current_cpu_percent"];
	        this.current_memory_percent = source["current_memory_percent"];
	        this.current_gpu_percent = source["current_gpu_percent"];
	        this.total_memory_mb = source["total_memory_mb"];
	        this.num_cpu = source["num_cpu"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class InputAssetReference {
	    asset_id: string;
	    sha256: string;
	    size_bytes: number;
	    content_type: string;
	    original_name: string;
	    name?: string;
	
	    static createFrom(source: any = {}) {
	        return new InputAssetReference(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.asset_id = source["asset_id"];
	        this.sha256 = source["sha256"];
	        this.size_bytes = source["size_bytes"];
	        this.content_type = source["content_type"];
	        this.original_name = source["original_name"];
	        this.name = source["name"];
	    }
	}
	export class JobDTO {
	    job_id: string;
	    job_type: string;
	    status: string;
	    priority: number;
	    total_tasks: number;
	    completed_tasks: number;
	    failed_tasks: number;
	    created_at: number;
	    completed_at?: number;
	
	    static createFrom(source: any = {}) {
	        return new JobDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.job_id = source["job_id"];
	        this.job_type = source["job_type"];
	        this.status = source["status"];
	        this.priority = source["priority"];
	        this.total_tasks = source["total_tasks"];
	        this.completed_tasks = source["completed_tasks"];
	        this.failed_tasks = source["failed_tasks"];
	        this.created_at = source["created_at"];
	        this.completed_at = source["completed_at"];
	    }
	}
	
	
	export class NetworkHealthDTO {
	    worker_id: string;
	    latency_ms: number;
	    bandwidth_mbps: number;
	    packet_loss_pct: number;
	    last_measurement: string;
	    measurement_count: number;
	    is_stale: boolean;
	    measured: boolean;
	
	    static createFrom(source: any = {}) {
	        return new NetworkHealthDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.worker_id = source["worker_id"];
	        this.latency_ms = source["latency_ms"];
	        this.bandwidth_mbps = source["bandwidth_mbps"];
	        this.packet_loss_pct = source["packet_loss_pct"];
	        this.last_measurement = source["last_measurement"];
	        this.measurement_count = source["measurement_count"];
	        this.is_stale = source["is_stale"];
	        this.measured = source["measured"];
	    }
	}
	
	
	export class OffloadRecommendationDTO {
	    application_id: string;
	    application_name: string;
	    category: string;
	    workload_potential: string;
	    confidence: number;
	    recommended_adapters: AdapterInfoDTO[];
	    resource_estimate?: ResourceEstimateDTO;
	    offload_benefits?: OffloadBenefitsDTO;
	    constraints: string[];
	    assessed_at: string;
	
	    static createFrom(source: any = {}) {
	        return new OffloadRecommendationDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.application_id = source["application_id"];
	        this.application_name = source["application_name"];
	        this.category = source["category"];
	        this.workload_potential = source["workload_potential"];
	        this.confidence = source["confidence"];
	        this.recommended_adapters = this.convertValues(source["recommended_adapters"], AdapterInfoDTO);
	        this.resource_estimate = this.convertValues(source["resource_estimate"], ResourceEstimateDTO);
	        this.offload_benefits = this.convertValues(source["offload_benefits"], OffloadBenefitsDTO);
	        this.constraints = source["constraints"];
	        this.assessed_at = source["assessed_at"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	
	export class ProcessStatusDTO {
	    name: string;
	    type: string;
	    pid: number;
	    status: string;
	    started_at?: string;
	    stopped_at?: string;
	    error?: string;
	    config?: Record<string, string>;
	
	    static createFrom(source: any = {}) {
	        return new ProcessStatusDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.type = source["type"];
	        this.pid = source["pid"];
	        this.status = source["status"];
	        this.started_at = source["started_at"];
	        this.stopped_at = source["stopped_at"];
	        this.error = source["error"];
	        this.config = source["config"];
	    }
	}
	export class RebalanceMoveDTO {
	    task_id: string;
	    source_worker_id: string;
	    dest_worker_id: string;
	    reason: string;
	    estimated_benefit: number;
	    requires_checkpoint: boolean;
	
	    static createFrom(source: any = {}) {
	        return new RebalanceMoveDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.task_id = source["task_id"];
	        this.source_worker_id = source["source_worker_id"];
	        this.dest_worker_id = source["dest_worker_id"];
	        this.reason = source["reason"];
	        this.estimated_benefit = source["estimated_benefit"];
	        this.requires_checkpoint = source["requires_checkpoint"];
	    }
	}
	export class RebalanceNetworkImpactDTO {
	    estimated_transfer_time_sec: number;
	    estimated_transfer_size_mb: number;
	    network_cost_score: number;
	
	    static createFrom(source: any = {}) {
	        return new RebalanceNetworkImpactDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.estimated_transfer_time_sec = source["estimated_transfer_time_sec"];
	        this.estimated_transfer_size_mb = source["estimated_transfer_size_mb"];
	        this.network_cost_score = source["network_cost_score"];
	    }
	}
	export class RebalanceResourceDeltaDTO {
	    cpu_cores_delta: number;
	    memory_bytes_delta: number;
	    slots_delta: number;
	    network_cost_delta: number;
	
	    static createFrom(source: any = {}) {
	        return new RebalanceResourceDeltaDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.cpu_cores_delta = source["cpu_cores_delta"];
	        this.memory_bytes_delta = source["memory_bytes_delta"];
	        this.slots_delta = source["slots_delta"];
	        this.network_cost_delta = source["network_cost_delta"];
	    }
	}
	export class RebalanceSafetyCheckDTO {
	    name: string;
	    passed: boolean;
	    description: string;
	
	    static createFrom(source: any = {}) {
	        return new RebalanceSafetyCheckDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.name = source["name"];
	        this.passed = source["passed"];
	        this.description = source["description"];
	    }
	}
	export class RebalancerPlanDTO {
	    id: string;
	    trigger: string;
	    moves: RebalanceMoveDTO[];
	    estimated_benefit: number;
	    requires_approval: boolean;
	    safety_checks: RebalanceSafetyCheckDTO[];
	    resource_delta: RebalanceResourceDeltaDTO;
	    network_impact: RebalanceNetworkImpactDTO;
	    created_at: string;
	
	    static createFrom(source: any = {}) {
	        return new RebalancerPlanDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.trigger = source["trigger"];
	        this.moves = this.convertValues(source["moves"], RebalanceMoveDTO);
	        this.estimated_benefit = source["estimated_benefit"];
	        this.requires_approval = source["requires_approval"];
	        this.safety_checks = this.convertValues(source["safety_checks"], RebalanceSafetyCheckDTO);
	        this.resource_delta = this.convertValues(source["resource_delta"], RebalanceResourceDeltaDTO);
	        this.network_impact = this.convertValues(source["network_impact"], RebalanceNetworkImpactDTO);
	        this.created_at = source["created_at"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	
	
	
	
	export class RuntimeCapabilityDTO {
	    runtime_id: string;
	    version: string;
	    executable_path: string;
	    supported_devices: string[];
	    supported_workloads: string[];
	    min_cpu_cores: number;
	    min_memory_bytes: number;
	    min_disk_bytes: number;
	    gpu_required: boolean;
	    min_gpu_vram_mb: number;
	    properties: Record<string, string>;
	
	    static createFrom(source: any = {}) {
	        return new RuntimeCapabilityDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.runtime_id = source["runtime_id"];
	        this.version = source["version"];
	        this.executable_path = source["executable_path"];
	        this.supported_devices = source["supported_devices"];
	        this.supported_workloads = source["supported_workloads"];
	        this.min_cpu_cores = source["min_cpu_cores"];
	        this.min_memory_bytes = source["min_memory_bytes"];
	        this.min_disk_bytes = source["min_disk_bytes"];
	        this.gpu_required = source["gpu_required"];
	        this.min_gpu_vram_mb = source["min_gpu_vram_mb"];
	        this.properties = source["properties"];
	    }
	}
	
	export class SecurityAdapterInfoDTO {
	    id: string;
	    version: string;
	    trusted: boolean;
	    permissions: string[];
	
	    static createFrom(source: any = {}) {
	        return new SecurityAdapterInfoDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.id = source["id"];
	        this.version = source["version"];
	        this.trusted = source["trusted"];
	        this.permissions = source["permissions"];
	    }
	}
	
	export class SecurityWorkerInfoDTO {
	    worker_id: string;
	    status: string;
	    cert_verified: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SecurityWorkerInfoDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.worker_id = source["worker_id"];
	        this.status = source["status"];
	        this.cert_verified = source["cert_verified"];
	    }
	}
	export class SecurityTLSConfigDTO {
	    enabled: boolean;
	    mtls: boolean;
	    dev_mode: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SecurityTLSConfigDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.enabled = source["enabled"];
	        this.mtls = source["mtls"];
	        this.dev_mode = source["dev_mode"];
	    }
	}
	export class SecurityStatusDTO {
	    tls: SecurityTLSConfigDTO;
	    workers: SecurityWorkerInfoDTO[];
	    adapters: SecurityAdapterInfoDTO[];
	    audit_enabled: boolean;
	
	    static createFrom(source: any = {}) {
	        return new SecurityStatusDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.tls = this.convertValues(source["tls"], SecurityTLSConfigDTO);
	        this.workers = this.convertValues(source["workers"], SecurityWorkerInfoDTO);
	        this.adapters = this.convertValues(source["adapters"], SecurityAdapterInfoDTO);
	        this.audit_enabled = source["audit_enabled"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	
	export class StringResponse {
	    value: string;
	    error?: string;
	
	    static createFrom(source: any = {}) {
	        return new StringResponse(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.value = source["value"];
	        this.error = source["error"];
	    }
	}
	export class SubmitJobConfig {
	    priority?: number;
	    share_weight?: number;
	    execution_constraints?: ExecutionConstraintsDTO;
	    metadata?: Record<string, string>;
	    additional_config?: Record<string, any>;
	
	    static createFrom(source: any = {}) {
	        return new SubmitJobConfig(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.priority = source["priority"];
	        this.share_weight = source["share_weight"];
	        this.execution_constraints = this.convertValues(source["execution_constraints"], ExecutionConstraintsDTO);
	        this.metadata = source["metadata"];
	        this.additional_config = source["additional_config"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class SubmitWorkloadRequest {
	    workload_id?: string;
	    adapter_id?: string;
	    workload_type: string;
	    priority?: number;
	    share_weight?: number;
	    config?: Record<string, any>;
	    execution_constraints?: ExecutionConstraintsDTO;
	    metadata?: Record<string, string>;
	    input_assets?: InputAssetReference[];
	    owner_id?: string;
	
	    static createFrom(source: any = {}) {
	        return new SubmitWorkloadRequest(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.workload_id = source["workload_id"];
	        this.adapter_id = source["adapter_id"];
	        this.workload_type = source["workload_type"];
	        this.priority = source["priority"];
	        this.share_weight = source["share_weight"];
	        this.config = source["config"];
	        this.execution_constraints = this.convertValues(source["execution_constraints"], ExecutionConstraintsDTO);
	        this.metadata = source["metadata"];
	        this.input_assets = this.convertValues(source["input_assets"], InputAssetReference);
	        this.owner_id = source["owner_id"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class TaskDTO {
	    task_id: string;
	    job_id: string;
	    worker_id?: string;
	    status: string;
	    created_at: number;
	    started_at?: number;
	    completed_at?: number;
	    retries: number;
	    error?: string;
	    cpu_utilization?: number;
	    memory_utilization?: number;
	
	    static createFrom(source: any = {}) {
	        return new TaskDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.task_id = source["task_id"];
	        this.job_id = source["job_id"];
	        this.worker_id = source["worker_id"];
	        this.status = source["status"];
	        this.created_at = source["created_at"];
	        this.started_at = source["started_at"];
	        this.completed_at = source["completed_at"];
	        this.retries = source["retries"];
	        this.error = source["error"];
	        this.cpu_utilization = source["cpu_utilization"];
	        this.memory_utilization = source["memory_utilization"];
	    }
	}
	
	
	
	export class VersionInfoDTO {
	    version: string;
	    platform: string;
	
	    static createFrom(source: any = {}) {
	        return new VersionInfoDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.version = source["version"];
	        this.platform = source["platform"];
	    }
	}
	export class WorkerCapabilitiesDTO {
	    worker_id: string;
	    hostname: string;
	    cpu_cores: number;
	    available_cpu: number;
	    total_memory_mb: number;
	    available_memory_mb: number;
	    total_disk_mb: number;
	    available_disk_mb: number;
	    gpu_info: GPUInfoDTO[];
	    os: string;
	    arch: string;
	    max_concurrent_tasks: number;
	    available_slots: number;
	    current_load: number;
	    supported_workload_types: string[];
	    last_updated: string;
	
	    static createFrom(source: any = {}) {
	        return new WorkerCapabilitiesDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.worker_id = source["worker_id"];
	        this.hostname = source["hostname"];
	        this.cpu_cores = source["cpu_cores"];
	        this.available_cpu = source["available_cpu"];
	        this.total_memory_mb = source["total_memory_mb"];
	        this.available_memory_mb = source["available_memory_mb"];
	        this.total_disk_mb = source["total_disk_mb"];
	        this.available_disk_mb = source["available_disk_mb"];
	        this.gpu_info = this.convertValues(source["gpu_info"], GPUInfoDTO);
	        this.os = source["os"];
	        this.arch = source["arch"];
	        this.max_concurrent_tasks = source["max_concurrent_tasks"];
	        this.available_slots = source["available_slots"];
	        this.current_load = source["current_load"];
	        this.supported_workload_types = source["supported_workload_types"];
	        this.last_updated = source["last_updated"];
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	export class WorkerDTO {
	    worker_id: string;
	    hostname: string;
	    cpu_cores: number;
	    max_concurrent_tasks: number;
	    status: string;
	    last_heartbeat: number;
	    available_slots: number;
	    active_tasks: number;
	    cpu_utilization: number;
	    memory_utilization: number;
	    registered_at: number;
	    total_memory_bytes: number;
	    available_memory_bytes: number;
	    total_disk_bytes: number;
	    available_disk_bytes: number;
	    os: string;
	    arch: string;
	    gpus: GPUInfoDTO[];
	    supported_workload_types: string[];
	    runtime_capabilities: RuntimeCapabilityDTO[];
	
	    static createFrom(source: any = {}) {
	        return new WorkerDTO(source);
	    }
	
	    constructor(source: any = {}) {
	        if ('string' === typeof source) source = JSON.parse(source);
	        this.worker_id = source["worker_id"];
	        this.hostname = source["hostname"];
	        this.cpu_cores = source["cpu_cores"];
	        this.max_concurrent_tasks = source["max_concurrent_tasks"];
	        this.status = source["status"];
	        this.last_heartbeat = source["last_heartbeat"];
	        this.available_slots = source["available_slots"];
	        this.active_tasks = source["active_tasks"];
	        this.cpu_utilization = source["cpu_utilization"];
	        this.memory_utilization = source["memory_utilization"];
	        this.registered_at = source["registered_at"];
	        this.total_memory_bytes = source["total_memory_bytes"];
	        this.available_memory_bytes = source["available_memory_bytes"];
	        this.total_disk_bytes = source["total_disk_bytes"];
	        this.available_disk_bytes = source["available_disk_bytes"];
	        this.os = source["os"];
	        this.arch = source["arch"];
	        this.gpus = this.convertValues(source["gpus"], GPUInfoDTO);
	        this.supported_workload_types = source["supported_workload_types"];
	        this.runtime_capabilities = this.convertValues(source["runtime_capabilities"], RuntimeCapabilityDTO);
	    }
	
		convertValues(a: any, classs: any, asMap: boolean = false): any {
		    if (!a) {
		        return a;
		    }
		    if (a.slice && a.map) {
		        return (a as any[]).map(elem => this.convertValues(elem, classs));
		    } else if ("object" === typeof a) {
		        if (asMap) {
		            for (const key of Object.keys(a)) {
		                a[key] = new classs(a[key]);
		            }
		            return a;
		        }
		        return new classs(a);
		    }
		    return a;
		}
	}
	
	

}

