package security

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"net/http"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"
)

// UserRole represents the role of a user.
type UserRole string

const (
	RoleAdmin    UserRole = "admin"
	RoleOperator UserRole = "operator"
	RoleViewer   UserRole = "viewer"
)

// Session represents an authenticated user session.
type Session struct {
	ID        string
	UserID    string
	Role      UserRole
	CreatedAt time.Time
	ExpiresAt time.Time
	LastSeen  time.Time
	IP        string
	UserAgent string
	Data      map[string]string
}

// IsExpired checks if the session has expired.
func (s *Session) IsExpired() bool {
	return time.Now().After(s.ExpiresAt)
}

// IsValid checks if the session is valid.
func (s *Session) IsValid() bool {
	return !s.IsExpired() && s.UserID != ""
}

// User represents a registered user.
type User struct {
	ID           string
	Username     string
	PasswordHash string
	Role         UserRole
	CreatedAt    time.Time
	LastLogin    *time.Time
	FailedLogins int
	LockedUntil  *time.Time
}

// SessionManager manages user sessions.
type SessionManager struct {
	mu           sync.RWMutex
	sessions     map[string]*Session
	users        map[string]*User // username -> user
	userByID     map[string]*User // userID -> user
	sessionTTL   time.Duration
	csrfSecret   []byte
	cookieName   string
	secureCookie bool
	sameSite     http.SameSite
}

// NewSessionManager creates a new session manager.
func NewSessionManager(sessionTTL time.Duration, secureCookie bool) *SessionManager {
	if sessionTTL <= 0 {
		sessionTTL = 24 * time.Hour
	}

	csrfSecret := make([]byte, 32)
	rand.Read(csrfSecret)

	return &SessionManager{
		sessions:     make(map[string]*Session),
		users:        make(map[string]*User),
		userByID:     make(map[string]*User),
		sessionTTL:   sessionTTL,
		csrfSecret:   csrfSecret,
		cookieName:   "nexus_session",
		secureCookie: secureCookie,
		sameSite:     http.SameSiteLaxMode,
	}
}

// CreateUser creates a new user with a hashed password.
func (sm *SessionManager) CreateUser(username, password string, role UserRole) (*User, error) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	if _, exists := sm.users[username]; exists {
		return nil, fmt.Errorf("user already exists: %s", username)
	}

	if len(password) < 12 {
		return nil, errors.New("password must be at least 12 characters")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, fmt.Errorf("hash password: %w", err)
	}

	user := &User{
		ID:           generateUserID(),
		Username:     username,
		PasswordHash: string(hash),
		Role:         role,
		CreatedAt:    time.Now(),
	}

	sm.users[username] = user
	sm.userByID[user.ID] = user

	return user, nil
}

// GetUserByUsername returns a user by username.
func (sm *SessionManager) GetUserByUsername(username string) (*User, bool) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	user, ok := sm.users[username]
	return user, ok
}

// GetUserByID returns a user by ID.
func (sm *SessionManager) GetUserByID(userID string) (*User, bool) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()
	user, ok := sm.userByID[userID]
	return user, ok
}

// Authenticate verifies a username and password, returning a session if successful.
func (sm *SessionManager) Authenticate(username, password, ip, userAgent string) (*Session, error) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	user, ok := sm.users[username]
	if !ok {
		return nil, errors.New("invalid credentials")
	}

	// Check if locked
	if user.LockedUntil != nil && time.Now().Before(*user.LockedUntil) {
		return nil, errors.New("account temporarily locked")
	}

	// Verify password
	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(password)); err != nil {
		user.FailedLogins++
		if user.FailedLogins >= 5 {
			lockUntil := time.Now().Add(15 * time.Minute)
			user.LockedUntil = &lockUntil
		}
		return nil, errors.New("invalid credentials")
	}

	// Reset failed logins on success
	user.FailedLogins = 0
	user.LockedUntil = nil
	now := time.Now()
	user.LastLogin = &now

	// Create session
	session := &Session{
		ID:        generateSessionID(),
		UserID:    user.ID,
		Role:      user.Role,
		CreatedAt: now,
		ExpiresAt: now.Add(sm.sessionTTL),
		LastSeen:  now,
		IP:        ip,
		UserAgent: userAgent,
		Data:      make(map[string]string),
	}

	sm.sessions[session.ID] = session

	return session, nil
}

// GetSession returns a session by ID.
func (sm *SessionManager) GetSession(sessionID string) (*Session, bool) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	session, ok := sm.sessions[sessionID]
	if !ok {
		return nil, false
	}

	if session.IsExpired() {
		return nil, false
	}

	// Update last seen
	session.LastSeen = time.Now()
	return session, true
}

// DeleteSession deletes a session (logout).
func (sm *SessionManager) DeleteSession(sessionID string) {
	sm.mu.Lock()
	defer sm.mu.Unlock()
	delete(sm.sessions, sessionID)
}

// RevokeAllUserSessions revokes all sessions for a user.
func (sm *SessionManager) RevokeAllUserSessions(userID string) {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	for id, session := range sm.sessions {
		if session.UserID == userID {
			delete(sm.sessions, id)
		}
	}
}

// CleanupExpiredSessions removes expired sessions.
func (sm *SessionManager) CleanupExpiredSessions() {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	now := time.Now()
	for id, session := range sm.sessions {
		if now.After(session.ExpiresAt) {
			delete(sm.sessions, id)
		}
	}
}

// SetSessionData sets data in a session.
func (sm *SessionManager) SetSessionData(sessionID, key, value string) error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	session, ok := sm.sessions[sessionID]
	if !ok {
		return errors.New("session not found")
	}

	if session.Data == nil {
		session.Data = make(map[string]string)
	}
	session.Data[key] = value
	return nil
}

// GetSessionData gets data from a session.
func (sm *SessionManager) GetSessionData(sessionID, key string) (string, bool) {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	session, ok := sm.sessions[sessionID]
	if !ok {
		return "", false
	}

	if session.Data == nil {
		return "", false
	}

	value, ok := session.Data[key]
	return value, ok
}

// GenerateCSRFToken generates a CSRF token for a session.
func (sm *SessionManager) GenerateCSRFToken(sessionID string) (string, error) {
	sm.mu.RLock()
	session, ok := sm.sessions[sessionID]
	sm.mu.RUnlock()

	if !ok {
		return "", errors.New("session not found")
	}

	// Create HMAC of session ID with secret
	// Simplified: use random token stored in session
	token := make([]byte, 32)
	rand.Read(token)
	tokenStr := base64.URLEncoding.EncodeToString(token)

	sm.mu.Lock()
	session.Data["csrf_token"] = tokenStr
	sm.mu.Unlock()

	return tokenStr, nil
}

// ValidateCSRFToken validates a CSRF token.
func (sm *SessionManager) ValidateCSRFToken(sessionID, token string) bool {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	session, ok := sm.sessions[sessionID]
	if !ok {
		return false
	}

	storedToken, ok := session.Data["csrf_token"]
	if !ok {
		return false
	}

	return subtleConstantTimeCompare(storedToken, token)
}

// SetCookie sets the session cookie on the response.
func (sm *SessionManager) SetCookie(w http.ResponseWriter, sessionID string, expires time.Time) {
	cookie := &http.Cookie{
		Name:     sm.cookieName,
		Value:    sessionID,
		Path:     "/",
		HttpOnly: true,
		Secure:   sm.secureCookie,
		SameSite: sm.sameSite,
		Expires:  expires,
	}
	http.SetCookie(w, cookie)
}

// ClearCookie clears the session cookie.
func (sm *SessionManager) ClearCookie(w http.ResponseWriter) {
	cookie := &http.Cookie{
		Name:     sm.cookieName,
		Value:    "",
		Path:     "/",
		HttpOnly: true,
		Secure:   sm.secureCookie,
		SameSite: sm.sameSite,
		MaxAge:   -1,
		Expires:  time.Unix(0, 0),
	}
	http.SetCookie(w, cookie)
}

// GetSessionFromRequest extracts the session from an HTTP request.
func (sm *SessionManager) GetSessionFromRequest(r *http.Request) (*Session, error) {
	cookie, err := r.Cookie(sm.cookieName)
	if err != nil {
		fmt.Printf("DEBUG SESSION: cookie not found: %v\n", err)
		return nil, err
	}

	fmt.Printf("DEBUG SESSION: found cookie %s=%s\n", sm.cookieName, cookie.Value)
	session, ok := sm.GetSession(cookie.Value)
	if !ok {
		fmt.Printf("DEBUG SESSION: session not found for cookie value\n")
		return nil, errors.New("invalid or expired session")
	}

	return session, nil
}

// RequireAuth is a middleware that requires authentication.
func (sm *SessionManager) RequireAuth(next http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		session, err := sm.GetSessionFromRequest(r)
		if err != nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		// Add session to request context
		ctx := WithSession(r.Context(), session)
		next(w, r.WithContext(ctx))
	}
}

// RequireRole is a middleware that requires a specific role.
func (sm *SessionManager) RequireRole(role UserRole, next http.HandlerFunc) http.HandlerFunc {
	return sm.RequireAuth(func(w http.ResponseWriter, r *http.Request) {
		session := SessionFromContext(r.Context())
		if session == nil {
			http.Error(w, "Unauthorized", http.StatusUnauthorized)
			return
		}

		if !session.Role.CanAccess(role) {
			http.Error(w, "Forbidden", http.StatusForbidden)
			return
		}

		next(w, r)
	})
}

// CanAccess checks if a role can access a required role level.
// Admin > Operator > Viewer
func (r UserRole) CanAccess(required UserRole) bool {
	roleHierarchy := map[UserRole]int{
		RoleAdmin:    3,
		RoleOperator: 2,
		RoleViewer:   1,
	}

	currentLevel := roleHierarchy[r]
	requiredLevel := roleHierarchy[required]

	return currentLevel >= requiredLevel
}

// ListSessions returns all active sessions for a user.
func (sm *SessionManager) ListSessions(userID string) []*Session {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	var result []*Session
	for _, session := range sm.sessions {
		if session.UserID == userID && !session.IsExpired() {
			result = append(result, session)
		}
	}
	return result
}

// ListAllSessions returns all active sessions (admin only).
func (sm *SessionManager) ListAllSessions() []*Session {
	sm.mu.RLock()
	defer sm.mu.RUnlock()

	var result []*Session
	for _, session := range sm.sessions {
		if !session.IsExpired() {
			result = append(result, session)
		}
	}
	return result
}

// ChangePassword changes a user's password.
func (sm *SessionManager) ChangePassword(username, oldPassword, newPassword string) error {
	sm.mu.Lock()
	defer sm.mu.Unlock()

	user, ok := sm.users[username]
	if !ok {
		return errors.New("user not found")
	}

	if err := bcrypt.CompareHashAndPassword([]byte(user.PasswordHash), []byte(oldPassword)); err != nil {
		return errors.New("invalid current password")
	}

	if len(newPassword) < 12 {
		return errors.New("password must be at least 12 characters")
	}

	hash, err := bcrypt.GenerateFromPassword([]byte(newPassword), bcrypt.DefaultCost)
	if err != nil {
		return fmt.Errorf("hash password: %w", err)
	}

	user.PasswordHash = string(hash)
	return nil
}

// generateSessionID generates a cryptographically secure session ID.
func generateSessionID() string {
	bytes := make([]byte, 32)
	rand.Read(bytes)
	return base64.URLEncoding.EncodeToString(bytes)
}

// generateUserID generates a user ID.
func generateUserID() string {
	bytes := make([]byte, 16)
	rand.Read(bytes)
	return "usr_" + base64.URLEncoding.EncodeToString(bytes)
}

// subtleConstantTimeCompare compares strings in constant time.
func subtleConstantTimeCompare(a, b string) bool {
	if len(a) != len(b) {
		return false
	}
	result := 0
	for i := 0; i < len(a); i++ {
		result |= int(a[i] ^ b[i])
	}
	return result == 0
}

// Context key for session
type sessionContextKey string

const sessionKey sessionContextKey = "nexus_session"

// WithSession adds a session to the context.
func WithSession(ctx context.Context, session *Session) context.Context {
	return context.WithValue(ctx, sessionKey, session)
}

// SessionFromContext extracts the session from the context.
func SessionFromContext(ctx context.Context) *Session {
	if session, ok := ctx.Value(sessionKey).(*Session); ok {
		return session
	}
	return nil
}

// RoleFromContext extracts the role from the context.
func RoleFromContext(ctx context.Context) UserRole {
	if session := SessionFromContext(ctx); session != nil {
		return session.Role
	}
	return ""
}

// UserIDFromContext extracts the user ID from the context.
func UserIDFromContext(ctx context.Context) string {
	if session := SessionFromContext(ctx); session != nil {
		return session.UserID
	}
	return ""
}
