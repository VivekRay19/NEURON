package discovery

import (
	"context"
	"fmt"
	"net"
	"strings"
	"sync"
	"time"

	"github.com/grandcat/zeroconf"
	"github.com/rs/zerolog/log"
)

// DiscoveredCoordinator represents a discovered coordinator
type DiscoveredCoordinator struct {
	ID       string
	Name     string
	Address  string
	Port     int
	Metadata map[string]string
	LastSeen time.Time
}

// DiscoveryService handles mDNS/DNS-SD discovery
type DiscoveryService struct {
	mu           sync.RWMutex
	server       *zeroconf.Server
	resolver     *zeroconf.Resolver
	coordinators map[string]*DiscoveredCoordinator
	ctx          context.Context
	cancel       context.CancelFunc
	announceName string
	announcePort int
}

// NewDiscoveryService creates a new discovery service
func NewDiscoveryService(instanceName string, port int) *DiscoveryService {
	ctx, cancel := context.WithCancel(context.Background())
	return &DiscoveryService{
		coordinators: make(map[string]*DiscoveredCoordinator),
		ctx:          ctx,
		cancel:       cancel,
		announceName: instanceName,
		announcePort: port,
	}
}

// StartAnnouncing starts announcing this coordinator via mDNS
func (d *DiscoveryService) StartAnnouncing(info map[string]string) error {
	if d.server != nil {
		return fmt.Errorf("already announcing")
	}

	// Prepare TXT record data
	txt := make([]string, 0, len(info))
	for k, v := range info {
		txt = append(txt, fmt.Sprintf("%s=%s", k, v))
	}

	// Get local IP
	ip, err := getLocalIP()
	if err != nil {
		return fmt.Errorf("failed to get local IP: %w", err)
	}

	server, err := zeroconf.Register(
		d.announceName,    // instance name
		"_nexus._tcp",     // service type
		"local.",          // domain
		d.announcePort,    // port
		txt,               // TXT record
		[]net.Interface{}, // interfaces (empty = all)
	)
	if err != nil {
		return fmt.Errorf("failed to register mDNS service: %w", err)
	}

	d.server = server
	log.Info().
		Str("instance", d.announceName).
		Str("ip", ip).
		Int("port", d.announcePort).
		Msg("Started mDNS announcement")

	return nil
}

// StopAnnouncing stops announcing this coordinator
func (d *DiscoveryService) StopAnnouncing() error {
	if d.server == nil {
		return nil
	}

	d.server.Shutdown()

	d.server = nil
	log.Info().Msg("Stopped mDNS announcement")
	return nil
}

// StartDiscovering starts discovering coordinators
func (d *DiscoveryService) StartDiscovering(ctx context.Context) error {
	if d.resolver != nil {
		return fmt.Errorf("already discovering")
	}

	resolver, err := zeroconf.NewResolver(nil)
	if err != nil {
		return fmt.Errorf("failed to create mDNS resolver: %w", err)
	}

	d.resolver = resolver

	// Start browsing for services
	entries := make(chan *zeroconf.ServiceEntry)
	go func() {
		for entry := range entries {
			d.handleServiceEntry(entry)
		}
	}()

	if err := resolver.Browse(ctx, "_nexus._tcp", "local.", entries); err != nil {
		return fmt.Errorf("failed to browse mDNS: %w", err)
	}

	log.Info().Msg("Started mDNS discovery")
	return nil
}

// StopDiscovering stops discovering coordinators
func (d *DiscoveryService) StopDiscovering() error {
	if d.resolver == nil {
		return nil
	}

	d.cancel()
	d.resolver = nil
	log.Info().Msg("Stopped mDNS discovery")
	return nil
}

// handleServiceEntry processes a discovered service entry
func (d *DiscoveryService) handleServiceEntry(entry *zeroconf.ServiceEntry) {
	d.mu.Lock()
	defer d.mu.Unlock()

	// Extract info from TXT record
	metadata := make(map[string]string)
	for _, txt := range entry.Text {
		parts := strings.SplitN(txt, "=", 2)
		if len(parts) == 2 {
			metadata[parts[0]] = parts[1]
		}
	}

	// Get IP address
	var ip string
	if len(entry.AddrIPv4) > 0 {
		ip = entry.AddrIPv4[0].String()
	} else if len(entry.AddrIPv6) > 0 {
		ip = entry.AddrIPv6[0].String()
	}

	if ip == "" {
		log.Debug().Str("instance", entry.Instance).Msg("No IP address for discovered coordinator")
		return
	}

	coord := &DiscoveredCoordinator{
		ID:       entry.Instance,
		Name:     entry.Instance,
		Address:  ip,
		Port:     entry.Port,
		Metadata: metadata,
		LastSeen: time.Now(),
	}

	d.coordinators[entry.Instance] = coord
	log.Info().
		Str("instance", entry.Instance).
		Str("ip", ip).
		Int("port", entry.Port).
		Msg("Discovered coordinator")
}

// GetDiscoveredCoordinators returns all discovered coordinators
func (d *DiscoveryService) GetDiscoveredCoordinators() []*DiscoveredCoordinator {
	d.mu.RLock()
	defer d.mu.RUnlock()

	coordinators := make([]*DiscoveredCoordinator, 0, len(d.coordinators))
	for _, c := range d.coordinators {
		coordinators = append(coordinators, c)
	}
	return coordinators
}

// GetCoordinator returns a specific coordinator by ID
func (d *DiscoveryService) GetCoordinator(id string) (*DiscoveredCoordinator, bool) {
	d.mu.RLock()
	defer d.mu.RUnlock()
	c, ok := d.coordinators[id]
	return c, ok
}

// Shutdown shuts down the discovery service
func (d *DiscoveryService) Shutdown() {
	d.StopAnnouncing()
	d.StopDiscovering()
	d.cancel()
}

// getLocalIP returns the local IP address
func getLocalIP() (string, error) {
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return "", err
	}
	defer conn.Close()

	localAddr := conn.LocalAddr().(*net.UDPAddr)
	return localAddr.IP.String(), nil
}
