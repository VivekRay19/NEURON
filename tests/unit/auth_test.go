package coordinator_test

import (
	"testing"
	"time"

	"github.com/VivekRay19/NEURON/internal/security"
)

func TestSessionManagerAuth(t *testing.T) {
	sm := security.NewSessionManager(24*time.Hour, false)

	// Create a user
	user, err := sm.CreateUser("testuser", "password123456", security.RoleAdmin)
	if err != nil {
		t.Fatalf("CreateUser failed: %v", err)
	}
	t.Logf("Created user: %+v", user)

	// Authenticate
	session, err := sm.Authenticate("testuser", "password123456", "127.0.0.1", "test-agent")
	if err != nil {
		t.Fatalf("Authenticate failed: %v", err)
	}
	t.Logf("Session: %+v", session)
}

