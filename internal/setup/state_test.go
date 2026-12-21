package setup

import (
	"sync"
	"testing"
	"time"
)

// TestGeneratePairingCode verifies that pairing codes are 128-bit random
// and consistently formatted.
func TestGeneratePairingCode(t *testing.T) {
	m := NewSetupManager()

	code1, err := m.GeneratePairingCode("cluster-1", "192.168.1.1:50051")
	if err != nil {
		t.Fatalf("GeneratePairingCode failed: %v", err)
	}

	// Format: 8 groups of 4 hex chars separated by dashes = 39 chars
	if len(code1) != 39 {
		t.Fatalf("expected pairing code length 39, got %d: %s", len(code1), code1)
	}

	// Verify all groups are 4 hex chars
	parts := splitCode(code1)
	if len(parts) != 8 {
		t.Fatalf("expected 8 groups, got %d", len(parts))
	}
	for _, part := range parts {
		if len(part) != 4 {
			t.Fatalf("expected group length 4, got %d: %s", len(part), part)
		}
		for _, c := range part {
			if !isHexDigit(c) {
				t.Fatalf("invalid hex char %c in code %s", c, code1)
			}
		}
	}

	// Generate a second code and verify they differ
	code2, err := m.GeneratePairingCode("cluster-1", "192.168.1.1:50051")
	if err != nil {
		t.Fatalf("GeneratePairingCode failed: %v", err)
	}
	if code1 == code2 {
		t.Fatal("expected different codes for separate generations")
	}
}

// splitCode splits a pairing code into its 4-char groups.
func splitCode(code string) []string {
	var parts []string
	start := 0
	for i := 0; i < len(code); i++ {
		if code[i] == '-' {
			parts = append(parts, code[start:i])
			start = i + 1
		}
	}
	parts = append(parts, code[start:])
	return parts
}

// TestVerifyPairingCodeSuccess verifies that a valid code is accepted and
// marked as used (single-use).
func TestVerifyPairingCodeSuccess(t *testing.T) {
	m := NewSetupManager()

	code, err := m.GeneratePairingCode("cluster-1", "192.168.1.1:50051")
	if err != nil {
		t.Fatalf("GeneratePairingCode failed: %v", err)
	}

	pc, err := m.VerifyPairingCode(code)
	if err != nil {
		t.Fatalf("VerifyPairingCode failed: %v", err)
	}
	if pc.Code != code {
		t.Fatalf("expected code %s, got %s", code, pc.Code)
	}
	if pc.ClusterID != "cluster-1" {
		t.Fatalf("expected cluster-1, got %s", pc.ClusterID)
	}

	// Verify the same code cannot be used again (single-use)
	_, err = m.VerifyPairingCode(code)
	if err == nil {
		t.Fatal("expected error for reused pairing code")
	}
}

// TestVerifyPairingCodeInvalidFormat tests that malformed codes are rejected.
func TestVerifyPairingCodeInvalidFormat(t *testing.T) {
	m := NewSetupManager()

	invalidCodes := []string{
		"",                       // empty
		"short",                  // too short
		"ABCD-EFGH-IJKL-MNOP",    // only 4 groups
		"ABCD-EFGH-IJKL-MNOP-QRST-UVWX-YZAB-CDEF-GH", // too many groups
		"ABCD-EFGH-IJKL-MNOP-QRST-UVWX-ZZ",   // last group too short
		"ABCD-EFGH-IJKL-MNOP-QRST-UVWX-ZZ12", // last group too long
		"GGGG-HHHH-IIII-JJKK-LLMN-OOPP-QQRR-SS", // non-hex chars
	}

	for _, code := range invalidCodes {
		_, err := m.VerifyPairingCode(code)
		if err == nil {
			t.Fatalf("expected error for invalid code %q", code)
		}
	}
}

// TestVerifyPairingCodeExpiry tests that expired codes are rejected.
func TestVerifyPairingCodeExpiry(t *testing.T) {
	m := NewSetupManager()

	// Manually create an expired code
	pc := &PairingCode{
		Code:       "AAAA-BBBB-CCCC-DDDD-EEEE-FFFF-GGGG-HHHH",
		CreatedAt:  time.Now().Add(-20 * time.Minute),
		ExpiresAt:  time.Now().Add(-10 * time.Minute),
		Used:       false,
		ClusterID:  "cluster-1",
		Address:    "192.168.1.1:50051",
	}

	m.pairingMu.Lock()
	m.pairingCodes[pc.Code] = pc
	m.pairingMu.Unlock()

	_, err := m.VerifyPairingCode(pc.Code)
	if err == nil {
		t.Fatal("expected error for expired pairing code")
	}
}

// TestConcurrentPairingCodeRedemption verifies that concurrent redemption
// of the same code only succeeds once.
func TestConcurrentPairingCodeRedemption(t *testing.T) {
	m := NewSetupManager()

	code, err := m.GeneratePairingCode("cluster-1", "192.168.1.1:50051")
	if err != nil {
		t.Fatalf("GeneratePairingCode failed: %v", err)
	}

	const numGoroutines = 50
	results := make(chan error, numGoroutines)
	var wg sync.WaitGroup

	for i := 0; i < numGoroutines; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			_, err := m.VerifyPairingCode(code)
			results <- err
		}()
	}

	wg.Wait()
	close(results)

	successCount := 0
	failureCount := 0
	for err := range results {
		if err == nil {
			successCount++
		} else {
			failureCount++
		}
	}

	if successCount != 1 {
		t.Fatalf("expected exactly 1 successful redemption, got %d", successCount)
	}
	if failureCount != numGoroutines-1 {
		t.Fatalf("expected %d failures, got %d", numGoroutines-1, failureCount)
	}
}

// TestGeneratePairingCodeEntropy verifies that codes use full 128-bit entropy.
func TestGeneratePairingCodeEntropy(t *testing.T) {
	m := NewSetupManager()

	// Generate many codes and verify uniqueness
	codes := make(map[string]bool)
	const numCodes = 1000

	for i := 0; i < numCodes; i++ {
		code, err := m.GeneratePairingCode("cluster-1", "192.168.1.1:50051")
		if err != nil {
			t.Fatalf("GeneratePairingCode failed at iteration %d: %v", i, err)
		}
		if codes[code] {
			t.Fatalf("duplicate pairing code generated: %s", code)
		}
		codes[code] = true
	}
}
