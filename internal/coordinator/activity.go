package coordinator

import (
	"sync"
	"time"
)

// Activity is a human-readable cluster event shown on the dashboard.
type Activity struct {
	ID        int64  `json:"id"`
	Timestamp int64  `json:"timestamp"`
	Type      string `json:"type"`
	Severity  string `json:"severity"`
	Message   string `json:"message"`
}

// ActivityLog is a bounded in-memory event log. It intentionally does not
// store secrets; callers are responsible for passing only safe messages.
type ActivityLog struct {
	mu      sync.RWMutex
	entries []Activity
	nextID  int64
	limit   int
}

// NewActivityLog creates a bounded activity log.
func NewActivityLog(limit int) *ActivityLog {
	if limit <= 0 {
		limit = 200
	}
	return &ActivityLog{limit: limit}
}

// Add appends an event, dropping the oldest event when the log is full.
func (l *ActivityLog) Add(kind, severity, message string) Activity {
	l.mu.Lock()
	defer l.mu.Unlock()

	l.nextID++
	entry := Activity{
		ID:        l.nextID,
		Timestamp: time.Now().UnixMilli(),
		Type:      kind,
		Severity:  severity,
		Message:   message,
	}
	l.entries = append(l.entries, entry)
	if len(l.entries) > l.limit {
		l.entries = append([]Activity(nil), l.entries[len(l.entries)-l.limit:]...)
	}
	return entry
}

// List returns up to limit events, newest first.
func (l *ActivityLog) List(limit int) []Activity {
	l.mu.RLock()
	defer l.mu.RUnlock()

	if limit <= 0 || limit > len(l.entries) {
		limit = len(l.entries)
	}
	result := make([]Activity, 0, limit)
	for i := len(l.entries) - 1; i >= 0 && len(result) < limit; i-- {
		result = append(result, l.entries[i])
	}
	return result
}
