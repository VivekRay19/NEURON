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

// MDNSDiscoveryService handles mDNS/DNS-SD discovery
type MDNSDiscoveryService struct {
	mu            sync.RWMutex
	server        *zeroconf.Server
	resolver      *zeroconf.Resolver
	coordinators  map[string]*DiscoveredCoordinator
	ctx           context.Context
	cancel        context.CancelFunc
	announceName  string
	announcePort  int
	entries       chan *zeroconf.ServiceEntry
	// Interface filtering for multi-homed machines
	preferredInterfaces []string
}

// NewMDNSDiscoveryService creates a new mDNS discovery service
func NewMDNSDiscoveryService(instanceName string, port int) *MDNSDiscoveryService {
	ctx, cancel := context.WithCancel(context.Background())
	return &MDNSDiscoveryService{
		coordinators: make(map[string]*DiscoveredCoordinator),
		ctx:          ctx,
		cancel:       cancel,
		announceName: instanceName,
		announcePort: port,
		entries:      make(chan *zeroconf.ServiceEntry, 32),
	}
}

// SetPreferredInterfaces sets the preferred network interfaces for mDNS
// Use interface names (e.g., "Ethernet", "Wi-Fi") or leave empty for all interfaces
func (d *MDNSDiscoveryService) SetPreferredInterfaces(ifaceNames []string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.preferredInterfaces = ifaceNames
}

// getPreferredInterfaces returns the network interfaces to use for mDNS
func (d *MDNSDiscoveryService) getPreferredInterfaces() []net.Interface {
	d.mu.RLock()
	defer d.mu.RUnlock()

	if len(d.preferredInterfaces) == 0 {
		return nil // Use all interfaces
	}

	interfaces, err := net.Interfaces()
	if err != nil {
		return nil
	}

	var result []net.Interface
	for _, name := range d.preferredInterfaces {
		for _, iface := range interfaces {
			if iface.Name == name {
				result = append(result, iface)
				break
			}
		}
	}
	return result
}

// StartAnnouncing starts announcing this coordinator via mDNS
func (d *MDNSDiscoveryService) StartAnnouncing(info map[string]string) error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.server != nil {
		return fmt.Errorf("already announcing")
	}

	// Prepare TXT record data
	txt := make([]string, 0, len(info))
	for k, v := range info {
		txt = append(txt, fmt.Sprintf("%s=%s", k, v))
	}

	iface := d.getPreferredInterfaces()
	server, err := zeroconf.Register(d.announceName, "_nexus._tcp", "local.", d.announcePort, txt, iface)
	if err != nil {
		return fmt.Errorf("failed to register mDNS service: %w", err)
	}

	d.server = server
	log.Info().Str("name", d.announceName).Int("port", d.announcePort).Msg("Started mDNS announcement")
	return nil
}

// StopAnnouncing stops the mDNS announcement
func (d *MDNSDiscoveryService) StopAnnouncing() {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.server != nil {
		d.server.Shutdown()
		d.server = nil
		log.Info().Msg("Stopped mDNS announcement")
	}
}

// StartDiscovering starts discovering other coordinators via mDNS
func (d *MDNSDiscoveryService) StartDiscovering(ctx context.Context) error {
	d.mu.Lock()
	if d.resolver != nil {
		d.mu.Unlock()
		return fmt.Errorf("already discovering")
	}
	d.mu.Unlock()

	resolver, err := zeroconf.NewResolver(nil)
	if err != nil {
		return fmt.Errorf("failed to create mDNS resolver: %w", err)
	}

	d.mu.Lock()
	d.resolver = resolver
	d.mu.Unlock()

	entries := make(chan *zeroconf.ServiceEntry, 32)
	go func() {
		if err := resolver.Browse(ctx, "_nexus._tcp", "local.", entries); err != nil {
			log.Error().Err(err).Msg("mDNS browse failed")
		}
	}()

	go func() {
		for {
			select {
			case <-ctx.Done():
				return
			case entry, ok := <-entries:
				if !ok {
					return
				}
				d.processEntry(entry)
			}
		}
	}()

	log.Info().Msg("Started mDNS discovery")
	return nil
}

// StopDiscovering stops the mDNS discovery
func (d *MDNSDiscoveryService) StopDiscovering() {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.resolver != nil {
		// The resolver will be stopped when the context is cancelled
		d.resolver = nil
		log.Info().Msg("Stopped mDNS discovery")
	}
}

// processEntry processes a discovered mDNS entry
func (d *MDNSDiscoveryService) processEntry(entry *zeroconf.ServiceEntry) {
	d.mu.Lock()
	defer d.mu.Unlock()

	// Extract metadata from TXT records
	metadata := make(map[string]string)
	for _, txt := range entry.Text {
		parts := strings.SplitN(txt, "=", 2)
		if len(parts) == 2 {
			metadata[parts[0]] = parts[1]
		}
	}

	// Determine the address to use
	addr := ""
	for _, ip := range entry.AddrIPv4 {
		if ip.IsLoopback() {
			continue
		}
		addr = ip.String()
		break
	}
	if addr == "" {
		for _, ip := range entry.AddrIPv6 {
			if !ip.IsLoopback() {
				addr = ip.String()
				break
			}
		}
	}

	id := entry.ServiceInstanceName()
	coordinator := &DiscoveredCoordinator{
		ID:       id,
		Name:     entry.ServiceInstanceName(),
		Address:  addr,
		Port:     entry.Port,
		Metadata: metadata,
		LastSeen: time.Now(),
	}

	d.coordinators[id] = coordinator
	log.Debug().Str("id", id).Str("addr", addr).Int("port", entry.Port).Msg("Discovered coordinator via mDNS")
}

// GetDiscoveredCoordinators returns all discovered coordinators
func (d *MDNSDiscoveryService) GetDiscoveredCoordinators() []*DiscoveredCoordinator {
	d.mu.RLock()
	defer d.mu.RUnlock()

	result := make([]*DiscoveredCoordinator, 0, len(d.coordinators))
	for _, c := range d.coordinators {
		result = append(result, c)
	}
	return result
}

// Shutdown shuts down the mDNS discovery service
func (d *MDNSDiscoveryService) Shutdown() {
	d.StopAnnouncing()
	d.StopDiscovering()
	d.cancel()
}