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

// NewDiscoveryService creates a new discovery service
func NewDiscoveryService(instanceName string, port int) *DiscoveryService {
	ctx, cancel := context.WithCancel(context.Background())
	return &DiscoveryService{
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
func (d *DiscoveryService) SetPreferredInterfaces(ifaceNames []string) {
	d.mu.Lock()
	defer d.mu.Unlock()
	d.preferredInterfaces = ifaceNames
}

// getPreferredInterfaces returns the network interfaces to use for mDNS
func (d *DiscoveryService) getPreferredInterfaces() []net.Interface {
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
func (d *DiscoveryService) StartAnnouncing(info map[string]string) error {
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

	// Get local IP
	ip, err := getLocalIP()
	if err != nil {
		return fmt.Errorf("failed to get local IP: %w", err)
	}

	// Get preferred interfaces for announcement
	var ifaces []net.Interface
	if ifaces = d.getPreferredInterfaces(); len(ifaces) == 0 {
		ifaces = []net.Interface{} // Empty = all interfaces
	}

	server, err := zeroconf.Register(
		d.announceName,    // instance name
		"_nexus._tcp",     // service type
		"local.",          // domain
		d.announcePort,    // port
		txt,               // TXT record
		ifaces,            // interfaces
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
	d.mu.Lock()
	defer d.mu.Unlock()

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
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.resolver != nil {
		return fmt.Errorf("already discovering")
	}

	resolver, err := zeroconf.NewResolver(nil)
	if err != nil {
		return fmt.Errorf("failed to create mDNS resolver: %w", err)
	}

	d.resolver = resolver
	d.ctx, d.cancel = context.WithCancel(ctx)

	// Start browsing for services
	entries := make(chan *zeroconf.ServiceEntry)
	d.entries = entries
	go func() {
		for entry := range entries {
			d.handleServiceEntry(entry)
		}
	}()

	// Browse on all interfaces or preferred ones
	var ifaces []net.Interface
	if ifaces = d.getPreferredInterfaces(); len(ifaces) == 0 {
		ifaces = nil // nil = all interfaces
	}

	if err := resolver.Browse(ctx, "_nexus._tcp", "local.", entries); err != nil {
		return fmt.Errorf("failed to browse mDNS: %w", err)
	}

	log.Info().Msg("Started mDNS discovery")
	return nil
}

// StopDiscovering stops discovering coordinators
func (d *DiscoveryService) StopDiscovering() error {
	d.mu.Lock()
	defer d.mu.Unlock()

	if d.resolver == nil {
		return nil
	}

	d.cancel()
	close(d.entries)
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

	// Get IP address - prefer IPv4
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

	// Check for duplicate - if we already have this coordinator with same address/port, update LastSeen
	existing, exists := d.coordinators[entry.Instance]
	if exists && existing.Address == entry.AddrIPv4[0].String() && existing.Port == entry.Port {
		existing.LastSeen = time.Now()
		existing.Metadata = metadata // Update metadata in case it changed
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
		// Return copies to avoid external mutation
		coordinators = append(coordinators, &DiscoveredCoordinator{
			ID:       c.ID,
			Name:     c.Name,
			Address:  c.Address,
			Port:     c.Port,
			Metadata: c.Metadata,
			LastSeen: c.LastSeen,
		})
	}
	return coordinators
}

// GetCoordinator returns a specific coordinator by ID
func (d *DiscoveryService) GetCoordinator(id string) (*DiscoveredCoordinator, bool) {
	d.mu.RLock()
	defer d.mu.RUnlock()

	c, ok := d.coordinators[id]
	if !ok {
		return nil, false
	}
	return &DiscoveredCoordinator{
		ID:       c.ID,
		Name:     c.Name,
		Address:  c.Address,
		Port:     c.Port,
		Metadata: c.Metadata,
		LastSeen: c.LastSeen,
	}, true
}

// CleanupStaleEntries removes coordinators that haven't been seen recently
func (d *DiscoveryService) CleanupStaleEntries(maxAge time.Duration) {
	d.mu.Lock()
	defer d.mu.Unlock()

	now := time.Now()
	for id, coord := range d.coordinators {
		if now.Sub(coord.LastSeen) > maxAge {
			delete(d.coordinators, id)
			log.Debug().Str("id", id).Msg("Removed stale coordinator entry")
		}
	}
}

// Shutdown shuts down the discovery service
func (d *DiscoveryService) Shutdown() {
	d.StopAnnouncing()
	d.StopDiscovering()
	d.cancel()
}

// getLocalIP returns the local IP address by enumerating network interfaces
func getLocalIP() (string, error) {
	interfaces, err := net.Interfaces()
	if err != nil {
		return "", err
	}

	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
				if ipnet.IP.To4() != nil {
					return ipnet.IP.String(), nil
				}
			}
		}
	}

	// Fallback: try the old method if no LAN interface found
	conn, err := net.Dial("udp", "8.8.8.8:80")
	if err != nil {
		return "", err
	}
	defer conn.Close()

	localAddr := conn.LocalAddr().(*net.UDPAddr)
	return localAddr.IP.String(), nil
}

// GetLocalIPs returns all local IPv4 addresses for manual coordinator connection fallback
func GetLocalIPs() ([]string, error) {
	var ips []string
	interfaces, err := net.Interfaces()
	if err != nil {
		return nil, err
	}

	for _, iface := range interfaces {
		if iface.Flags&net.FlagUp == 0 || iface.Flags&net.FlagLoopback != 0 {
			continue
		}
		addrs, err := iface.Addrs()
		if err != nil {
			continue
		}
		for _, addr := range addrs {
			if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
				if ipnet.IP.To4() != nil {
					ips = append(ips, ipnet.IP.String())
				}
			}
		}
	}

	// Deduplicate
	seen := make(map[string]bool)
	var result []string
	for _, ip := range ips {
		if !seen[ip] {
			seen[ip] = true
			result = append(result, ip)
		}
	}

	if len(result) == 0 {
		// Fallback
		conn, err := net.Dial("udp", "8.8.8.8:80")
		if err == nil {
			defer conn.Close()
			localAddr := conn.LocalAddr().(*net.UDPAddr)
			result = append(result, localAddr.IP.String())
		}
	}

	return result, nil
}