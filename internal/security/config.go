package security

import (
	"crypto/tls"
	"crypto/x509"
	"fmt"
	"os"
	"path/filepath"
	"time"
)

// TLSConfig holds TLS configuration for secure communication.
type TLSConfig struct {
	// Enabled controls whether TLS is required for remote connections.
	// When false, only loopback plaintext is allowed (development mode).
	Enabled bool

	// InsecureDevMode allows plaintext on non-loopback addresses.
	// MUST be explicitly enabled; never default on.
	// WARNING: Disables all transport security for LAN communication.
	InsecureDevMode bool

	// CertFile is the path to the coordinator's certificate file (PEM).
	CertFile string

	// KeyFile is the path to the coordinator's private key file (PEM).
	KeyFile string

	// ClientCAFile is the path to the CA certificate file for verifying client certificates (mTLS).
	// If empty, mutual TLS is not enforced.
	ClientCAFile string

	// ServerCAFile is the path to the CA certificate file for verifying the coordinator's certificate (worker side).
	// If empty, system trust store is used.
	ServerCAFile string

	// CertDirectory is the directory containing certificate files for automatic management.
	// Used for enrollment and rotation.
	CertDirectory string

	// MinVersion is the minimum TLS version (default: TLS 1.2).
	MinVersion uint16

	// CipherSuites is the list of allowed cipher suites (default: secure Go defaults).
	CipherSuites []uint16

	// RequireClientCert enforces client certificate validation for all connections.
	// When true, connections without a valid client certificate are rejected.
	RequireClientCert bool
}

// DefaultTLSConfig returns a secure default configuration.
func DefaultTLSConfig() *TLSConfig {
	return &TLSConfig{
		Enabled:           true,
		InsecureDevMode:   false,
		MinVersion:        tls.VersionTLS12,
		RequireClientCert: true,
	}
}

// LoadTLSCredentials loads certificate and key from files.
func (c *TLSConfig) LoadTLSCredentials() (*tls.Certificate, error) {
	if c.CertFile == "" || c.KeyFile == "" {
		return nil, fmt.Errorf("cert_file and key_file are required when TLS is enabled")
	}
	cert, err := tls.LoadX509KeyPair(c.CertFile, c.KeyFile)
	if err != nil {
		return nil, fmt.Errorf("load key pair: %w", err)
	}
	return &cert, nil
}

// LoadClientCAs loads the CA pool for verifying client certificates.
func (c *TLSConfig) LoadClientCAs() (*x509.CertPool, error) {
	if c.ClientCAFile == "" {
		return nil, nil
	}
	caCert, err := os.ReadFile(c.ClientCAFile)
	if err != nil {
		return nil, fmt.Errorf("read client CA file: %w", err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caCert) {
		return nil, fmt.Errorf("failed to parse client CA certificates")
	}
	return pool, nil
}

// LoadServerCAs loads the CA pool for verifying server certificates (worker side).
func (c *TLSConfig) LoadServerCAs() (*x509.CertPool, error) {
	if c.ServerCAFile == "" {
		// Use system trust store
		return nil, nil
	}
	caCert, err := os.ReadFile(c.ServerCAFile)
	if err != nil {
		return nil, fmt.Errorf("read server CA file: %w", err)
	}
	pool := x509.NewCertPool()
	if !pool.AppendCertsFromPEM(caCert) {
		return nil, fmt.Errorf("failed to parse server CA certificates")
	}
	return pool, nil
}

// ServerTLSConfig returns a tls.Config for the coordinator gRPC/HTTP server.
func (c *TLSConfig) ServerTLSConfig() (*tls.Config, error) {
	if !c.Enabled {
		return nil, fmt.Errorf("TLS is not enabled")
	}

	cert, err := c.LoadTLSCredentials()
	if err != nil {
		return nil, err
	}

	clientCAs, err := c.LoadClientCAs()
	if err != nil {
		return nil, err
	}

	clientAuth := tls.NoClientCert
	if c.RequireClientCert {
		if clientCAs == nil {
			return nil, fmt.Errorf("require_client_cert=true but no client CA configured")
		}
		clientAuth = tls.RequireAndVerifyClientCert
	} else if clientCAs != nil {
		clientAuth = tls.VerifyClientCertIfGiven
	}

	return &tls.Config{
		Certificates:             []tls.Certificate{*cert},
		ClientAuth:               clientAuth,
		ClientCAs:                clientCAs,
		MinVersion:               c.MinVersion,
		CipherSuites:             c.CipherSuites,
		CurvePreferences:         []tls.CurveID{tls.X25519, tls.CurveP256},
		PreferServerCipherSuites: true,
		Time:                     time.Now,
		Rand:                     nil, // Use crypto/rand
	}, nil
}

// ClientTLSConfig returns a tls.Config for the worker gRPC client.
func (c *TLSConfig) ClientTLSConfig() (*tls.Config, error) {
	if !c.Enabled {
		return nil, fmt.Errorf("TLS is not enabled")
	}

	cert, err := c.LoadTLSCredentials()
	if err != nil {
		return nil, err
	}

	serverCAs, err := c.LoadServerCAs()
	if err != nil {
		return nil, err
	}

	// For mTLS, the worker also presents its certificate
	return &tls.Config{
		Certificates:     []tls.Certificate{*cert},
		RootCAs:          serverCAs,
		MinVersion:       c.MinVersion,
		CipherSuites:     c.CipherSuites,
		CurvePreferences: []tls.CurveID{tls.X25519, tls.CurveP256},
		ServerName:       "", // Set per-connection
		Time:             time.Now,
		Rand:             nil,
	}, nil
}

// InsecureDevServerConfig returns a tls.Config that allows plaintext on loopback only.
// This is for local development ONLY and should never be used in production.
func InsecureDevServerConfig() *tls.Config {
	return nil // nil means no TLS (plaintext)
}

// EnsureCertDirectory creates the certificate directory if it doesn't exist.
func (c *TLSConfig) EnsureCertDirectory() error {
	if c.CertDirectory == "" {
		return nil
	}
	return os.MkdirAll(c.CertDirectory, 0700)
}

// CertPaths returns the standard certificate file paths for a given identity.
func (c *TLSConfig) CertPaths(identity string) (certFile, keyFile string) {
	if c.CertDirectory == "" {
		return "", ""
	}
	base := filepath.Join(c.CertDirectory, identity)
	return base + ".crt", base + ".key"
}
