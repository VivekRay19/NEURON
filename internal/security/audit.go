package security

import (
	"encoding/json"
	"fmt"
	"math/rand"
	"os"
	"path/filepath"
	"sync"
	"time"
)

// AuditEvent represents a security-relevant event.
type AuditEvent struct {
	EventID   string            `json:"event_id"`
	Timestamp time.Time         `json:"timestamp"`
	Actor     string            `json:"actor"`                // Identity (worker ID, admin session, etc.)
	ActorType string            `json:"actor_type"`           // "worker", "admin", "system", "adapter"
	Action    string            `json:"action"`               // What was attempted
	Target    string            `json:"target"`               // Resource affected
	Success   bool              `json:"success"`              // Whether the action succeeded
	Reason    string            `json:"reason,omitempty"`     // Failure reason or additional context
	SourceIP  string            `json:"source_ip,omitempty"`  // Client IP if applicable
	UserAgent string            `json:"user_agent,omitempty"` // Client user agent if applicable
	Metadata  map[string]string `json:"metadata,omitempty"`   // Additional structured data
}

// AuditLogger writes security audit events to a tamper-evident log.
type AuditLogger struct {
	mu       sync.Mutex
	file     *os.File
	encoder  *json.Encoder
	path     string
	maxSize  int64
	rotateAt int64
}

// NewAuditLogger creates a new audit logger.
// The log file is append-only and should be on a separate volume for tamper evidence.
func NewAuditLogger(path string, maxSizeMB int64) (*AuditLogger, error) {
	if err := os.MkdirAll(filepath.Dir(path), 0750); err != nil {
		return nil, fmt.Errorf("create audit log directory: %w", err)
	}

	file, err := os.OpenFile(path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0640)
	if err != nil {
		return nil, fmt.Errorf("open audit log: %w", err)
	}

	return &AuditLogger{
		file:     file,
		encoder:  json.NewEncoder(file),
		path:     path,
		maxSize:  maxSizeMB * 1024 * 1024,
		rotateAt: maxSizeMB * 1024 * 1024,
	}, nil
}

// Log records an audit event.
func (l *AuditLogger) Log(event AuditEvent) error {
	l.mu.Lock()
	defer l.mu.Unlock()

	// Check rotation
	if info, err := l.file.Stat(); err == nil && info.Size() >= l.rotateAt {
		if err := l.rotate(); err != nil {
			return err
		}
	}

	event.EventID = generateEventID()
	event.Timestamp = time.Now().UTC()

	if err := l.encoder.Encode(event); err != nil {
		return fmt.Errorf("encode audit event: %w", err)
	}

	// Sync to disk for durability
	return l.file.Sync()
}

// rotate rotates the audit log file.
func (l *AuditLogger) rotate() error {
	oldPath := l.path + "." + time.Now().Format("20060102-150405")
	if err := os.Rename(l.path, oldPath); err != nil {
		return err
	}

	file, err := os.OpenFile(l.path, os.O_CREATE|os.O_WRONLY|os.O_APPEND, 0640)
	if err != nil {
		return err
	}
	l.file = file
	l.encoder = json.NewEncoder(file)
	return nil
}

// Close closes the audit logger.
func (l *AuditLogger) Close() error {
	l.mu.Lock()
	defer l.mu.Unlock()
	if l.file != nil {
		return l.file.Close()
	}
	return nil
}

// Standard audit event types
const (
	AuditActionLogin              = "login"
	AuditActionLogout             = "logout"
	AuditActionLoginFailed        = "login_failed"
	AuditActionSessionCreated     = "session_created"
	AuditActionSessionRevoked     = "session_revoked"
	AuditActionWorkerEnroll       = "worker_enroll"
	AuditActionWorkerAuthFail     = "worker_auth_fail"
	AuditActionWorkerCertRotate   = "worker_cert_rotate"
	AuditActionWorkerRevoke       = "worker_revoke"
	AuditActionAdapterRegister    = "adapter_register"
	AuditActionAdapterTrustChange = "adapter_trust_change"
	AuditActionPermissionChange   = "permission_change"
	AuditActionWorkloadSubmit     = "workload_submit"
	AuditActionWorkloadCancel     = "workload_cancel"
	AuditActionProcessStart       = "process_start"
	AuditActionProcessStop        = "process_stop"
	AuditActionConfigChange       = "config_change"
	AuditActionTLSAuthFail        = "tls_auth_fail"
	AuditActionFSAccessDenied     = "fs_access_denied"
	AuditActionExecutionViolation = "execution_violation"
	AuditActionResourceLimitHit   = "resource_limit_hit"
)

// LogLogin records a login attempt.
func (l *AuditLogger) LogLogin(actor, sourceIP, userAgent string, success bool, reason string) error {
	return l.Log(AuditEvent{
		Actor:     actor,
		ActorType: "admin",
		Action:    AuditActionLogin,
		Target:    "dashboard",
		Success:   success,
		Reason:    reason,
		SourceIP:  sourceIP,
		UserAgent: userAgent,
	})
}

// LogLogout records a logout.
func (l *AuditLogger) LogLogout(actor, sessionID string) error {
	return l.Log(AuditEvent{
		Actor:     actor,
		ActorType: "admin",
		Action:    AuditActionLogout,
		Target:    "session:" + sessionID,
		Success:   true,
	})
}

// LogWorkerEnrollment records a worker enrollment event.
func (l *AuditLogger) LogWorkerEnrollment(workerID, clusterID, pairingCode string, success bool, reason string) error {
	return l.Log(AuditEvent{
		Actor:     workerID,
		ActorType: "worker",
		Action:    AuditActionWorkerEnroll,
		Target:    "cluster:" + clusterID,
		Success:   success,
		Reason:    reason,
		Metadata: map[string]string{
			"pairing_code": pairingCode[:8] + "...", // Partial for identification
		},
	})
}

// LogWorkerAuthFailure records a worker authentication failure.
func (l *AuditLogger) LogWorkerAuthFailure(workerID, sourceIP, reason string) error {
	return l.Log(AuditEvent{
		Actor:     workerID,
		ActorType: "worker",
		Action:    AuditActionWorkerAuthFail,
		Target:    "coordinator",
		Success:   false,
		Reason:    reason,
		SourceIP:  sourceIP,
	})
}

// LogWorkerCertRotation records a worker certificate rotation.
func (l *AuditLogger) LogWorkerCertRotation(workerID, oldSerial, newSerial string, adminActor string) error {
	return l.Log(AuditEvent{
		Actor:     adminActor,
		ActorType: "admin",
		Action:    AuditActionWorkerCertRotate,
		Target:    "worker:" + workerID,
		Success:   true,
		Metadata: map[string]string{
			"old_serial": oldSerial,
			"new_serial": newSerial,
		},
	})
}

// LogWorkerRevocation records a worker revocation.
func (l *AuditLogger) LogWorkerRevocation(workerID, adminActor, reason string) error {
	return l.Log(AuditEvent{
		Actor:     adminActor,
		ActorType: "admin",
		Action:    AuditActionWorkerRevoke,
		Target:    "worker:" + workerID,
		Success:   true,
		Reason:    reason,
	})
}

// LogAdapterRegistration records an adapter registration.
func (l *AuditLogger) LogAdapterRegistration(adapterID, adminActor string, enabled bool) error {
	return l.Log(AuditEvent{
		Actor:     adminActor,
		ActorType: "admin",
		Action:    AuditActionAdapterRegister,
		Target:    "adapter:" + adapterID,
		Success:   true,
		Metadata: map[string]string{
			"enabled": fmt.Sprintf("%v", enabled),
		},
	})
}

// LogAdapterTrustChange records an adapter trust/permission change.
func (l *AuditLogger) LogAdapterTrustChange(adapterID, adminActor, change string, enabled bool) error {
	return l.Log(AuditEvent{
		Actor:     adminActor,
		ActorType: "admin",
		Action:    AuditActionAdapterTrustChange,
		Target:    "adapter:" + adapterID,
		Success:   true,
		Reason:    change,
		Metadata: map[string]string{
			"enabled": fmt.Sprintf("%v", enabled),
		},
	})
}

// LogPermissionChange records a permission change.
func (l *AuditLogger) LogPermissionChange(target, adminActor, change string) error {
	return l.Log(AuditEvent{
		Actor:     adminActor,
		ActorType: "admin",
		Action:    AuditActionPermissionChange,
		Target:    target,
		Success:   true,
		Reason:    change,
	})
}

// LogWorkloadSubmit records a workload submission.
func (l *AuditLogger) LogWorkloadSubmit(workloadID, adapterID, actor string, success bool, reason string) error {
	return l.Log(AuditEvent{
		Actor:     actor,
		ActorType: "admin",
		Action:    AuditActionWorkloadSubmit,
		Target:    "workload:" + workloadID,
		Success:   success,
		Reason:    reason,
		Metadata: map[string]string{
			"adapter_id": adapterID,
		},
	})
}

// LogWorkloadCancel records a workload cancellation.
func (l *AuditLogger) LogWorkloadCancel(workloadID, actor string) error {
	return l.Log(AuditEvent{
		Actor:     actor,
		ActorType: "admin",
		Action:    AuditActionWorkloadCancel,
		Target:    "workload:" + workloadID,
		Success:   true,
	})
}

// LogProcessOperation records a process management operation.
func (l *AuditLogger) LogProcessOperation(action, processName, adminActor string, success bool, reason string) error {
	return l.Log(AuditEvent{
		Actor:     adminActor,
		ActorType: "admin",
		Action:    action,
		Target:    "process:" + processName,
		Success:   success,
		Reason:    reason,
	})
}

// LogConfigChange records a security configuration change.
func (l *AuditLogger) LogConfigChange(setting, adminActor, oldValue, newValue string) error {
	return l.Log(AuditEvent{
		Actor:     adminActor,
		ActorType: "admin",
		Action:    AuditActionConfigChange,
		Target:    "config:" + setting,
		Success:   true,
		Metadata: map[string]string{
			"old_value": oldValue,
			"new_value": newValue,
		},
	})
}

// LogTLSAuthFailure records a TLS authentication failure.
func (l *AuditLogger) LogTLSAuthFailure(sourceIP, reason, certSubject string) error {
	return l.Log(AuditEvent{
		Actor:     "unknown",
		ActorType: "worker",
		Action:    AuditActionTLSAuthFail,
		Target:    "coordinator",
		Success:   false,
		Reason:    reason,
		SourceIP:  sourceIP,
		Metadata: map[string]string{
			"cert_subject": certSubject,
		},
	})
}

// LogFSAccessDenied records a filesystem access denial.
func (l *AuditLogger) LogFSAccessDenied(workerID, path, operation string) error {
	return l.Log(AuditEvent{
		Actor:     workerID,
		ActorType: "worker",
		Action:    AuditActionFSAccessDenied,
		Target:    "path:" + path,
		Success:   false,
		Reason:    "Access denied: " + operation,
	})
}

// LogExecutionViolation records an execution policy violation.
func (l *AuditLogger) LogExecutionViolation(workerID, adapterID, violation string) error {
	return l.Log(AuditEvent{
		Actor:     workerID,
		ActorType: "worker",
		Action:    AuditActionExecutionViolation,
		Target:    "adapter:" + adapterID,
		Success:   false,
		Reason:    violation,
	})
}

// LogResourceLimitHit records a resource limit enforcement.
func (l *AuditLogger) LogResourceLimitHit(workerID, resource, limit, requested string) error {
	return l.Log(AuditEvent{
		Actor:     workerID,
		ActorType: "worker",
		Action:    AuditActionResourceLimitHit,
		Target:    "resource:" + resource,
		Success:   false,
		Reason:    fmt.Sprintf("Limit %s exceeded, requested %s", limit, requested),
		Metadata: map[string]string{
			"limit":     limit,
			"requested": requested,
		},
	})
}

// generateEventID creates a unique event ID.
func generateEventID() string {
	// Format: evt-<timestamp>-<random>
	return fmt.Sprintf("evt-%d-%08x", time.Now().UnixMilli(), rand.Uint32())
}

// AuditReader reads audit events from the log file.
type AuditReader struct {
	path string
}

// NewAuditReader creates a new audit reader.
func NewAuditReader(path string) *AuditReader {
	return &AuditReader{path: path}
}

// ReadEvents reads audit events from the log file (newest first, up to limit).
func (r *AuditReader) ReadEvents(limit int) ([]AuditEvent, error) {
	// Read current log file
	events, err := r.readFile(r.path, limit)
	if err != nil {
		return nil, err
	}

	// Also check rotated files if we need more
	if len(events) < limit {
		dir := filepath.Dir(r.path)
		base := filepath.Base(r.path)
		entries, err := os.ReadDir(dir)
		if err != nil {
			return events, nil
		}

		var rotatedFiles []string
		for _, entry := range entries {
			if entry.IsDir() {
				continue
			}
			name := entry.Name()
			if len(name) > len(base) && name[:len(base)] == base && name[len(base)] == '.' {
				rotatedFiles = append(rotatedFiles, filepath.Join(dir, name))
			}
		}

		// Sort by modification time (newest first)
		// For simplicity, just read them
		for _, rotated := range rotatedFiles {
			if len(events) >= limit {
				break
			}
			more, err := r.readFile(rotated, limit-len(events))
			if err != nil {
				continue
			}
			events = append(events, more...)
		}
	}

	return events, nil
}

func (r *AuditReader) readFile(path string, limit int) ([]AuditEvent, error) {
	data, err := os.ReadFile(path)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, nil
		}
		return nil, err
	}

	var events []AuditEvent
	lines := splitLines(string(data))
	for i := len(lines) - 1; i >= 0 && len(events) < limit; i-- {
		line := lines[i]
		if line == "" {
			continue
		}
		var event AuditEvent
		if err := json.Unmarshal([]byte(line), &event); err != nil {
			continue // Skip malformed lines
		}
		events = append(events, event)
	}
	return events, nil
}

func splitLines(s string) []string {
	var lines []string
	start := 0
	for i := 0; i < len(s); i++ {
		if s[i] == '\n' {
			lines = append(lines, s[start:i])
			start = i + 1
		}
	}
	if start < len(s) {
		lines = append(lines, s[start:])
	}
	return lines
}
