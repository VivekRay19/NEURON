package security

import (
	"crypto/rand"
	"crypto/rsa"
	"crypto/x509"
	"crypto/x509/pkix"
	"encoding/hex"
	"encoding/pem"
	"fmt"
	"math/big"
	"os"
	"path/filepath"
	"strings"
	"sync"
	"time"

	"github.com/rs/zerolog/log"
)

// EnrollmentManager handles worker enrollment and certificate lifecycle.
type EnrollmentManager struct {
	tlsConfig   *TLSConfig
	mu          sync.RWMutex
	enrollments map[string]*EnrollmentRecord // pairingCode -> record
	workerCerts map[string]*WorkerCertRecord // workerID -> record
	caCert      *x509.Certificate
	caKey       *rsa.PrivateKey
}

// EnrollmentRecord represents a pending worker enrollment.
type EnrollmentRecord struct {
	PairingCode  string
	WorkerID     string
	ClusterID    string
	ExpiresAt    time.Time
	CreatedAt    time.Time
	Used         bool
	AuthorizedAt *time.Time
	AuthorizedBy string // admin session ID
}

// WorkerCertRecord tracks issued worker certificates.
type WorkerCertRecord struct {
	WorkerID      string
	ClusterID     string
	Cert          *x509.Certificate
	CertPEM       []byte
	KeyPEM        []byte
	SerialNumber  *big.Int
	IssuedAt      time.Time
	ExpiresAt     time.Time
	Revoked       bool
	RevokedAt     *time.Time
	RevokedReason string
}

// NewEnrollmentManager creates a new enrollment manager.
// If caCert/caKey are nil, a new local CA is generated.
func NewEnrollmentManager(tlsConfig *TLSConfig, caCert *x509.Certificate, caKey *rsa.PrivateKey) (*EnrollmentManager, error) {
	em := &EnrollmentManager{
		tlsConfig:   tlsConfig,
		enrollments: make(map[string]*EnrollmentRecord),
		workerCerts: make(map[string]*WorkerCertRecord),
	}

	// Load or generate CA
	if caCert != nil && caKey != nil {
		em.caCert = caCert
		em.caKey = caKey
	} else {
		if err := em.generateOrLoadCA(); err != nil {
			return nil, err
		}
	}

	// Load existing worker certificates
	if err := em.loadWorkerCerts(); err != nil {
		log.Warn().Err(err).Msg("Failed to load existing worker certificates")
	}

	return em, nil
}

// generateOrLoadCA creates a new local CA or loads existing one.
func (em *EnrollmentManager) generateOrLoadCA() error {
	if em.tlsConfig.CertDirectory == "" {
		return fmt.Errorf("cert_directory required for CA management")
	}

	caCertPath := filepath.Join(em.tlsConfig.CertDirectory, "ca.crt")
	caKeyPath := filepath.Join(em.tlsConfig.CertDirectory, "ca.key")

	// Try to load existing CA
	if _, err := os.Stat(caCertPath); err == nil {
		certPEM, err := os.ReadFile(caCertPath)
		if err != nil {
			return err
		}
		keyPEM, err := os.ReadFile(caKeyPath)
		if err != nil {
			return err
		}

		cert, err := parseCertificate(certPEM)
		if err != nil {
			return err
		}
		key, err := parsePrivateKey(keyPEM)
		if err != nil {
			return err
		}
		em.caCert = cert
		em.caKey = key
		log.Info().Msg("Loaded existing local CA")
		return nil
	}

	// Generate new CA
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return fmt.Errorf("generate CA key: %w", err)
	}

	template := &x509.Certificate{
		SerialNumber: big.NewInt(1),
		Subject: pkix.Name{
			Organization: []string{"NEURON Cluster"},
			CommonName:   "NEURON Local CA",
		},
		NotBefore:             time.Now(),
		NotAfter:              time.Now().Add(10 * 365 * 24 * time.Hour), // 10 years
		KeyUsage:              x509.KeyUsageCertSign | x509.KeyUsageCRLSign,
		BasicConstraintsValid: true,
		IsCA:                  true,
		MaxPathLen:            1,
	}

	certDER, err := x509.CreateCertificate(rand.Reader, template, template, &key.PublicKey, key)
	if err != nil {
		return fmt.Errorf("create CA certificate: %w", err)
	}

	cert, err := x509.ParseCertificate(certDER)
	if err != nil {
		return fmt.Errorf("parse CA certificate: %w", err)
	}

	// Save CA
	if err := em.saveCA(cert, key); err != nil {
		return err
	}

	em.caCert = cert
	em.caKey = key
	log.Info().Msg("Generated new local CA")
	return nil
}

// saveCA persists the CA certificate and key.
func (em *EnrollmentManager) saveCA(cert *x509.Certificate, key *rsa.PrivateKey) error {
	if err := em.tlsConfig.EnsureCertDirectory(); err != nil {
		return err
	}

	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Raw})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})

	caCertPath := filepath.Join(em.tlsConfig.CertDirectory, "ca.crt")
	caKeyPath := filepath.Join(em.tlsConfig.CertDirectory, "ca.key")

	if err := os.WriteFile(caCertPath, certPEM, 0644); err != nil {
		return err
	}
	if err := os.WriteFile(caKeyPath, keyPEM, 0600); err != nil {
		return err
	}
	return nil
}

// loadWorkerCerts loads existing worker certificates from the cert directory.
func (em *EnrollmentManager) loadWorkerCerts() error {
	if em.tlsConfig.CertDirectory == "" {
		return nil
	}

	entries, err := os.ReadDir(em.tlsConfig.CertDirectory)
	if err != nil {
		return err
	}

	for _, entry := range entries {
		if entry.IsDir() || !strings.HasSuffix(entry.Name(), ".crt") {
			continue
		}
		if strings.HasPrefix(entry.Name(), "ca.") || strings.HasPrefix(entry.Name(), "coordinator.") {
			continue
		}

		workerID := strings.TrimSuffix(entry.Name(), ".crt")
		certPath := filepath.Join(em.tlsConfig.CertDirectory, entry.Name())
		keyPath := filepath.Join(em.tlsConfig.CertDirectory, workerID+".key")

		certPEM, err := os.ReadFile(certPath)
		if err != nil {
			continue
		}
		keyPEM, err := os.ReadFile(keyPath)
		if err != nil {
			continue
		}

		cert, err := parseCertificate(certPEM)
		if err != nil {
			continue
		}

		record := &WorkerCertRecord{
			WorkerID:     workerID,
			Cert:         cert,
			CertPEM:      certPEM,
			KeyPEM:       keyPEM,
			SerialNumber: cert.SerialNumber,
			IssuedAt:     cert.NotBefore,
			ExpiresAt:    cert.NotAfter,
		}

		// Extract cluster ID from certificate subject
		for _, ou := range cert.Subject.OrganizationalUnit {
			if strings.HasPrefix(ou, "cluster:") {
				record.ClusterID = strings.TrimPrefix(ou, "cluster:")
				break
			}
		}

		em.workerCerts[workerID] = record
	}

	log.Info().Int("loaded_certs", len(em.workerCerts)).Msg("Loaded worker certificates")
	return nil
}

// CreateEnrollment creates a new enrollment pairing code.
// The code is a short-lived, single-use token for secure worker onboarding.
func (em *EnrollmentManager) CreateEnrollment(workerID, clusterID string, ttl time.Duration) (string, error) {
	em.mu.Lock()
	defer em.mu.Unlock()

	// Generate cryptographically secure pairing code
	codeBytes := make([]byte, 16)
	if _, err := rand.Read(codeBytes); err != nil {
		return "", fmt.Errorf("generate pairing code: %w", err)
	}
	pairingCode := hex.EncodeToString(codeBytes)

	// Also create a human-readable short code
	shortCode := generateShortCode()

	record := &EnrollmentRecord{
		PairingCode: pairingCode,
		WorkerID:    workerID,
		ClusterID:   clusterID,
		ExpiresAt:   time.Now().Add(ttl),
		CreatedAt:   time.Now(),
	}

	em.enrollments[pairingCode] = record
	// Also index by short code for convenience
	em.enrollments[shortCode] = record

	log.Info().
		Str("worker_id", workerID).
		Str("cluster_id", clusterID).
		Dur("ttl", ttl).
		Msg("Created enrollment pairing code")

	return pairingCode, nil
}

// ValidateEnrollment checks a pairing code and returns the enrollment record.
func (em *EnrollmentManager) ValidateEnrollment(pairingCode string) (*EnrollmentRecord, error) {
	em.mu.RLock()
	record, ok := em.enrollments[pairingCode]
	em.mu.RUnlock()

	if !ok {
		return nil, fmt.Errorf("invalid or expired pairing code")
	}

	if record.Used {
		return nil, fmt.Errorf("pairing code already used")
	}

	if time.Now().After(record.ExpiresAt) {
		em.mu.Lock()
		delete(em.enrollments, pairingCode)
		em.mu.Unlock()
		return nil, fmt.Errorf("pairing code expired")
	}

	return record, nil
}

// AuthorizeEnrollment marks an enrollment as authorized by an admin.
func (em *EnrollmentManager) AuthorizeEnrollment(pairingCode, adminSessionID string) error {
	em.mu.Lock()
	defer em.mu.Unlock()

	record, ok := em.enrollments[pairingCode]
	if !ok {
		return fmt.Errorf("enrollment not found")
	}

	if record.Used {
		return fmt.Errorf("enrollment already used")
	}

	now := time.Now()
	record.AuthorizedAt = &now
	record.AuthorizedBy = adminSessionID

	log.Info().
		Str("worker_id", record.WorkerID).
		Str("admin_session", adminSessionID).
		Msg("Enrollment authorized")

	return nil
}

// IssueWorkerCertificate generates and signs a certificate for an enrolled worker.
func (em *EnrollmentManager) IssueWorkerCertificate(pairingCode string) (*WorkerCertRecord, error) {
	em.mu.Lock()
	defer em.mu.Unlock()

	record, ok := em.enrollments[pairingCode]
	if !ok {
		return nil, fmt.Errorf("enrollment not found")
	}

	if record.Used {
		return nil, fmt.Errorf("enrollment already used")
	}

	if record.AuthorizedAt == nil {
		return nil, fmt.Errorf("enrollment not authorized by admin")
	}

	if time.Now().After(record.ExpiresAt) {
		return nil, fmt.Errorf("enrollment expired")
	}

	// Generate worker key pair
	key, err := rsa.GenerateKey(rand.Reader, 2048)
	if err != nil {
		return nil, fmt.Errorf("generate worker key: %w", err)
	}

	// Create certificate template
	serial, err := rand.Int(rand.Reader, new(big.Int).Lsh(big.NewInt(1), 128))
	if err != nil {
		return nil, fmt.Errorf("generate serial: %w", err)
	}

	now := time.Now()
	template := &x509.Certificate{
		SerialNumber: serial,
		Subject: pkix.Name{
			Organization:       []string{"NEURON Cluster"},
			OrganizationalUnit: []string{fmt.Sprintf("cluster:%s", record.ClusterID), fmt.Sprintf("worker:%s", record.WorkerID)},
			CommonName:         record.WorkerID,
		},
		NotBefore:             now,
		NotAfter:              now.Add(365 * 24 * time.Hour), // 1 year
		KeyUsage:              x509.KeyUsageDigitalSignature | x509.KeyUsageKeyEncipherment,
		ExtKeyUsage:           []x509.ExtKeyUsage{x509.ExtKeyUsageClientAuth},
		BasicConstraintsValid: true,
		DNSNames:              []string{record.WorkerID},
		IPAddresses:           nil,
	}

	certDER, err := x509.CreateCertificate(rand.Reader, template, em.caCert, &key.PublicKey, em.caKey)
	if err != nil {
		return nil, fmt.Errorf("create worker certificate: %w", err)
	}

	cert, err := x509.ParseCertificate(certDER)
	if err != nil {
		return nil, fmt.Errorf("parse worker certificate: %w", err)
	}

	// Encode to PEM
	certPEM := pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: cert.Raw})
	keyPEM := pem.EncodeToMemory(&pem.Block{Type: "RSA PRIVATE KEY", Bytes: x509.MarshalPKCS1PrivateKey(key)})

	// Save to disk
	if em.tlsConfig.CertDirectory != "" {
		certPath, keyPath := em.tlsConfig.CertPaths(record.WorkerID)
		if err := os.WriteFile(certPath, certPEM, 0644); err != nil {
			return nil, fmt.Errorf("save worker cert: %w", err)
		}
		if err := os.WriteFile(keyPath, keyPEM, 0600); err != nil {
			return nil, fmt.Errorf("save worker key: %w", err)
		}
	}

	workerRecord := &WorkerCertRecord{
		WorkerID:     record.WorkerID,
		ClusterID:    record.ClusterID,
		Cert:         cert,
		CertPEM:      certPEM,
		KeyPEM:       keyPEM,
		SerialNumber: serial,
		IssuedAt:     now,
		ExpiresAt:    cert.NotAfter,
	}

	em.workerCerts[record.WorkerID] = workerRecord

	// Mark enrollment as used
	record.Used = true
	delete(em.enrollments, pairingCode)

	log.Info().
		Str("worker_id", record.WorkerID).
		Str("cluster_id", record.ClusterID).
		Time("expires_at", cert.NotAfter).
		Msg("Issued worker certificate")

	return workerRecord, nil
}

// GetWorkerCertificate returns the certificate record for a worker.
func (em *EnrollmentManager) GetWorkerCertificate(workerID string) (*WorkerCertRecord, bool) {
	em.mu.RLock()
	defer em.mu.RUnlock()
	record, ok := em.workerCerts[workerID]
	return record, ok
}

// RevokeWorkerCertificate revokes a worker's certificate.
func (em *EnrollmentManager) RevokeWorkerCertificate(workerID, reason string) error {
	em.mu.Lock()
	defer em.mu.Unlock()

	record, ok := em.workerCerts[workerID]
	if !ok {
		return fmt.Errorf("worker certificate not found")
	}

	if record.Revoked {
		return fmt.Errorf("certificate already revoked")
	}

	now := time.Now()
	record.Revoked = true
	record.RevokedAt = &now
	record.RevokedReason = reason

	// Remove certificate files
	if em.tlsConfig.CertDirectory != "" {
		certPath, keyPath := em.tlsConfig.CertPaths(workerID)
		os.Remove(certPath)
		os.Remove(keyPath)
	}

	log.Warn().
		Str("worker_id", workerID).
		Str("reason", reason).
		Msg("Revoked worker certificate")

	return nil
}

// IsRevoked checks if a certificate is revoked.
func (em *EnrollmentManager) IsRevoked(serialNumber *big.Int) bool {
	em.mu.RLock()
	defer em.mu.RUnlock()

	for _, record := range em.workerCerts {
		if record.Revoked && record.Cert != nil && record.Cert.SerialNumber.Cmp(serialNumber) == 0 {
			return true
		}
	}
	return false
}

// VerifyWorkerIdentity verifies that a worker's certificate matches its registered identity.
func (em *EnrollmentManager) VerifyWorkerIdentity(workerID string, cert *x509.Certificate) error {
	em.mu.RLock()
	defer em.mu.RUnlock()

	record, ok := em.workerCerts[workerID]
	if !ok {
		return fmt.Errorf("unknown worker: %s", workerID)
	}

	if record.Revoked {
		return fmt.Errorf("worker certificate revoked: %s", record.RevokedReason)
	}

	if cert.SerialNumber.Cmp(record.Cert.SerialNumber) != 0 {
		return fmt.Errorf("certificate mismatch for worker %s", workerID)
	}

	if time.Now().After(cert.NotAfter) {
		return fmt.Errorf("worker certificate expired")
	}

	return nil
}

// GetCACertificate returns the CA certificate.
func (em *EnrollmentManager) GetCACertificate() *x509.Certificate {
	return em.caCert
}

// GetCACertificatePEM returns the CA certificate as PEM.
func (em *EnrollmentManager) GetCACertificatePEM() []byte {
	if em.caCert == nil {
		return nil
	}
	return pem.EncodeToMemory(&pem.Block{Type: "CERTIFICATE", Bytes: em.caCert.Raw})
}

// ListWorkers returns all registered workers with their certificate status.
func (em *EnrollmentManager) ListWorkers() []WorkerCertInfo {
	em.mu.RLock()
	defer em.mu.RUnlock()

	var result []WorkerCertInfo
	for _, record := range em.workerCerts {
		result = append(result, WorkerCertInfo{
			WorkerID:      record.WorkerID,
			ClusterID:     record.ClusterID,
			IssuedAt:      record.IssuedAt,
			ExpiresAt:     record.ExpiresAt,
			Revoked:       record.Revoked,
			RevokedAt:     record.RevokedAt,
			RevokedReason: record.RevokedReason,
		})
	}
	return result
}

// WorkerCertInfo is a summary of worker certificate status.
type WorkerCertInfo struct {
	WorkerID      string     `json:"worker_id"`
	ClusterID     string     `json:"cluster_id"`
	IssuedAt      time.Time  `json:"issued_at"`
	ExpiresAt     time.Time  `json:"expires_at"`
	Revoked       bool       `json:"revoked"`
	RevokedAt     *time.Time `json:"revoked_at,omitempty"`
	RevokedReason string     `json:"revoked_reason,omitempty"`
}

// CleanupExpiredEnrollments removes expired enrollment records.
func (em *EnrollmentManager) CleanupExpiredEnrollments() {
	em.mu.Lock()
	defer em.mu.Unlock()

	now := time.Now()
	for code, record := range em.enrollments {
		if now.After(record.ExpiresAt) {
			delete(em.enrollments, code)
		}
	}
}

// parseCertificate parses a PEM-encoded certificate.
func parseCertificate(pemBytes []byte) (*x509.Certificate, error) {
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, fmt.Errorf("no PEM block found")
	}
	if block.Type != "CERTIFICATE" {
		return nil, fmt.Errorf("not a certificate: %s", block.Type)
	}
	return x509.ParseCertificate(block.Bytes)
}

// parsePrivateKey parses a PEM-encoded RSA private key.
func parsePrivateKey(pemBytes []byte) (*rsa.PrivateKey, error) {
	block, _ := pem.Decode(pemBytes)
	if block == nil {
		return nil, fmt.Errorf("no PEM block found")
	}
	if block.Type != "RSA PRIVATE KEY" && block.Type != "PRIVATE KEY" {
		return nil, fmt.Errorf("not a private key: %s", block.Type)
	}
	if block.Type == "RSA PRIVATE KEY" {
		return x509.ParsePKCS1PrivateKey(block.Bytes)
	}
	key, err := x509.ParsePKCS8PrivateKey(block.Bytes)
	if err != nil {
		return nil, err
	}
	rsaKey, ok := key.(*rsa.PrivateKey)
	if !ok {
		return nil, fmt.Errorf("not an RSA key")
	}
	return rsaKey, nil
}

// generateShortCode creates a human-readable pairing code.
func generateShortCode() string {
	// Format: XXXX-XXXX-XXXX (12 chars from base32)
	bytes := make([]byte, 8)
	rand.Read(bytes)
	encoded := make([]byte, 12)
	const alphabet = "ABCDEFGHIJKLMNOPQRSTUVWXYZ234567"
	for i := 0; i < 12; i++ {
		encoded[i] = alphabet[bytes[i%8]&31]
	}
	// Insert dashes
	return string(encoded[:4]) + "-" + string(encoded[4:8]) + "-" + string(encoded[8:12])
}
