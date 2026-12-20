package distribution

import (
	"database/sql"
	"encoding/json"
	"errors"
	"time"

	"github.com/VivekRay19/NEURON/internal/storage"
)

// RuntimeSettings holds the persisted, user-editable distribution settings.
// Policies are stored separately per application; this record holds global
// settings that must survive restarts.
type RuntimeSettings struct {
	GlobalMode                    DistributionMode     `json:"global_mode"`
	HostProtection                HostProtectionConfig `json:"host_protection"`
	RebalanceCooldownSec          int                  `json:"rebalance_cooldown_sec"`
	MinRebalanceImprovement       float64              `json:"min_rebalance_improvement"`
	NetworkMeasurementIntervalSec int                  `json:"network_measurement_interval_sec"`
	RebalanceIntervalSec          int                  `json:"rebalance_interval_sec"`
}

// DefaultRuntimeSettings returns the settings used before anything has been
// persisted.
func DefaultRuntimeSettings() *RuntimeSettings {
	return &RuntimeSettings{
		GlobalMode:                    ModeManual,
		HostProtection:                *DefaultHostProtectionConfig(),
		RebalanceCooldownSec:          30,
		MinRebalanceImprovement:       0.1,
		NetworkMeasurementIntervalSec: 30,
		RebalanceIntervalSec:          30,
	}
}

// Sanitize clamps values into supported ranges and fills in defaults.
func (rs *RuntimeSettings) Sanitize() {
	defaults := DefaultRuntimeSettings()
	if rs == nil {
		return
	}
	switch rs.GlobalMode {
	case ModeManual, ModeAutomatic, ModeHybrid:
	default:
		rs.GlobalMode = defaults.GlobalMode
	}
	if rs.RebalanceCooldownSec <= 0 {
		rs.RebalanceCooldownSec = defaults.RebalanceCooldownSec
	}
	if rs.MinRebalanceImprovement < 0 {
		rs.MinRebalanceImprovement = defaults.MinRebalanceImprovement
	}
	if rs.NetworkMeasurementIntervalSec <= 0 {
		rs.NetworkMeasurementIntervalSec = defaults.NetworkMeasurementIntervalSec
	}
	if rs.RebalanceIntervalSec <= 0 {
		rs.RebalanceIntervalSec = defaults.RebalanceIntervalSec
	}
	rs.HostProtection = sanitizeHostProtectionConfig(rs.HostProtection)
}

// SettingsStore persists RuntimeSettings in the distribution_settings table.
type SettingsStore struct {
	db *storage.DB
}

// NewSettingsStore creates a settings store backed by the given database.
func NewSettingsStore(db *storage.DB) *SettingsStore {
	return &SettingsStore{db: db}
}

const runtimeSettingsKey = "runtime"

// Load returns the persisted settings, or defaults when none exist yet.
func (s *SettingsStore) Load() (*RuntimeSettings, error) {
	settings, found, err := s.load()
	if err != nil {
		return nil, err
	}
	if !found {
		return DefaultRuntimeSettings(), nil
	}
	return settings, nil
}

// LoadOrDefault behaves like Load but returns the supplied defaults when no
// settings have been persisted yet.
func (s *SettingsStore) LoadOrDefault(defaults *RuntimeSettings) (*RuntimeSettings, error) {
	settings, found, err := s.load()
	if err != nil {
		return nil, err
	}
	if found {
		return settings, nil
	}
	if defaults == nil {
		defaults = DefaultRuntimeSettings()
	}
	defaults.Sanitize()
	return defaults, nil
}

func (s *SettingsStore) load() (*RuntimeSettings, bool, error) {
	var raw string
	err := s.db.QueryRow(`SELECT value FROM distribution_settings WHERE key = ?`, runtimeSettingsKey).Scan(&raw)
	if errors.Is(err, sql.ErrNoRows) {
		return nil, false, nil
	}
	if err != nil {
		return nil, false, err
	}

	settings := DefaultRuntimeSettings()
	if err := json.Unmarshal([]byte(raw), settings); err != nil {
		return nil, false, err
	}
	settings.Sanitize()
	return settings, true, nil
}

// Save writes the settings atomically, replacing any previous value.
func (s *SettingsStore) Save(settings *RuntimeSettings) error {
	if settings == nil {
		return errors.New("settings are required")
	}
	settings.Sanitize()
	raw, err := json.Marshal(settings)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(
		`INSERT INTO distribution_settings (key, value, updated_at) VALUES (?, ?, ?)
		 ON CONFLICT(key) DO UPDATE SET value = excluded.value, updated_at = excluded.updated_at`,
		runtimeSettingsKey, string(raw), time.Now().Unix(),
	)
	return err
}

