package auth

import (
	"context"
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha1" // #nosec G505 -- RFC 6238 TOTP requires HMAC-SHA1 interoperability.
	"crypto/sha256"
	"encoding/base32"
	"encoding/base64"
	"encoding/binary"
	"errors"
	"fmt"
	"net/url"
	"sort"
	"strings"
	"sync"
	"time"

	"golang.org/x/crypto/bcrypt"

	"gymops/server/internal/gym"
)

var (
	ErrInvalidCredentials = errors.New("invalid credentials")
	ErrInvalidMFA         = errors.New("invalid mfa code")
	ErrInvalidSession     = errors.New("invalid session")
	ErrChallengeExpired   = errors.New("mfa challenge expired")
	ErrEmailTaken         = errors.New("email already registered")
	ErrUserNotFound       = errors.New("user not found")
	ErrInvalidRole        = errors.New("invalid role")
	ErrInvalidInput       = errors.New("invalid input")
)

var validRoles = map[gym.Role]bool{
	gym.RoleSuperadmin:  true,
	gym.RoleAreaManager: true,
	gym.RoleBranchAdmin: true,
	gym.RoleFrontDesk:   true,
	gym.RoleTrainer:     true,
}

const (
	sessionLifetime   = 12 * time.Hour
	challengeLifetime = 5 * time.Minute
	maxMFAAttempts    = 5
)

type User struct {
	ID           string
	Name         string
	Email        string
	PasswordHash []byte
	Role         gym.Role
	BranchScope  []string
	MFAEnabled   bool
	MFASecret    string
	Active       bool
}

type PublicUser struct {
	ID          string   `json:"id"`
	Name        string   `json:"name"`
	Email       string   `json:"email"`
	Role        gym.Role `json:"role"`
	BranchScope []string `json:"branchScope"`
	MFAEnabled  bool     `json:"mfaEnabled"`
	Active      bool     `json:"active"`
}

type LoginResult struct {
	MFARequired bool       `json:"mfaRequired"`
	ChallengeID string     `json:"challengeId,omitempty"`
	Session     *Session   `json:"-"`
	User        PublicUser `json:"user"`
}

type Session struct {
	Token     string
	CSRFToken string
	User      PublicUser
	ExpiresAt time.Time
}

type storedSession struct {
	TokenHash [32]byte
	CSRFToken string
	UserID    string
	ExpiresAt time.Time
}

type challenge struct {
	UserID    string
	ExpiresAt time.Time
	Attempts  int
}

type Service struct {
	users      UserStore
	mu         sync.RWMutex
	sessions   map[[32]byte]storedSession
	challenges map[string]challenge
	now        func() time.Time
}

func NewService(users UserStore, now func() time.Time) *Service {
	return &Service{
		users:      users,
		sessions:   make(map[[32]byte]storedSession),
		challenges: make(map[string]challenge),
		now:        now,
	}
}

// MinPasswordLength is the minimum accepted password length.
const MinPasswordLength = 8

func PasswordHash(password string) ([]byte, error) {
	if len(password) < MinPasswordLength {
		return nil, fmt.Errorf("password must contain at least %d characters", MinPasswordLength)
	}
	return bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
}

// AddUser creates an active user. It is a convenience for tests and seeding.
func (s *Service) AddUser(user User) error {
	return s.createUser(context.Background(), user)
}

// EnsureUser creates the user only when the email is not registered yet, so
// startup seeding stays idempotent across restarts on a persistent store.
func (s *Service) EnsureUser(ctx context.Context, user User) error {
	if _, found, err := s.users.GetUserByEmail(ctx, user.Email); err != nil {
		return err
	} else if found {
		return nil
	}
	err := s.createUser(ctx, user)
	if errors.Is(err, ErrEmailTaken) {
		return nil
	}
	return err
}

func (s *Service) createUser(ctx context.Context, user User) error {
	if user.ID == "" || strings.TrimSpace(user.Name) == "" || user.Email == "" || len(user.PasswordHash) == 0 {
		return ErrInvalidInput
	}
	if !validRoles[user.Role] {
		return ErrInvalidRole
	}
	user.Name = strings.TrimSpace(user.Name)
	user.Email = normalizeEmail(user.Email)
	user.Active = true
	return s.users.CreateUser(ctx, user)
}

func (s *Service) Login(ctx context.Context, email, password string) (LoginResult, error) {
	user, exists, err := s.users.GetUserByEmail(ctx, email)
	if err != nil {
		return LoginResult{}, err
	}
	if !exists || !user.Active || bcrypt.CompareHashAndPassword(user.PasswordHash, []byte(password)) != nil {
		return LoginResult{}, ErrInvalidCredentials
	}
	public := publicUser(user)
	if user.MFAEnabled {
		challengeID, err := randomToken(24)
		if err != nil {
			return LoginResult{}, err
		}
		s.mu.Lock()
		s.challenges[challengeID] = challenge{UserID: user.ID, ExpiresAt: s.now().UTC().Add(challengeLifetime)}
		s.mu.Unlock()
		return LoginResult{MFARequired: true, ChallengeID: challengeID, User: public}, nil
	}
	session, err := s.createSession(user)
	return LoginResult{Session: session, User: public}, err
}

func (s *Service) VerifyMFA(ctx context.Context, challengeID, code string) (LoginResult, error) {
	now := s.now().UTC()
	s.mu.Lock()
	current, exists := s.challenges[challengeID]
	if !exists {
		s.mu.Unlock()
		return LoginResult{}, ErrInvalidMFA
	}
	if !current.ExpiresAt.After(now) {
		delete(s.challenges, challengeID)
		s.mu.Unlock()
		return LoginResult{}, ErrChallengeExpired
	}
	s.mu.Unlock()

	user, found, err := s.users.GetUserByID(ctx, current.UserID)
	if err != nil {
		return LoginResult{}, err
	}
	if !found || !user.Active || !validTOTP(user.MFASecret, code, now) {
		s.mu.Lock()
		if pending, ok := s.challenges[challengeID]; ok {
			pending.Attempts++
			if pending.Attempts >= maxMFAAttempts {
				delete(s.challenges, challengeID)
			} else {
				s.challenges[challengeID] = pending
			}
		}
		s.mu.Unlock()
		return LoginResult{}, ErrInvalidMFA
	}
	s.mu.Lock()
	delete(s.challenges, challengeID)
	s.mu.Unlock()

	session, err := s.createSession(user)
	return LoginResult{Session: session, User: publicUser(user)}, err
}

func (s *Service) GetSession(ctx context.Context, token string) (Session, error) {
	if token == "" {
		return Session{}, ErrInvalidSession
	}
	hash := sha256.Sum256([]byte(token))
	now := s.now().UTC()
	s.mu.RLock()
	stored, exists := s.sessions[hash]
	s.mu.RUnlock()
	if !exists || !stored.ExpiresAt.After(now) {
		if exists {
			s.mu.Lock()
			delete(s.sessions, hash)
			s.mu.Unlock()
		}
		return Session{}, ErrInvalidSession
	}
	user, found, err := s.users.GetUserByID(ctx, stored.UserID)
	if err != nil {
		return Session{}, err
	}
	if !found || !user.Active {
		s.mu.Lock()
		delete(s.sessions, hash)
		s.mu.Unlock()
		return Session{}, ErrInvalidSession
	}
	return Session{Token: token, CSRFToken: stored.CSRFToken, User: publicUser(user), ExpiresAt: stored.ExpiresAt}, nil
}

func (s *Service) Logout(_ context.Context, token string) {
	hash := sha256.Sum256([]byte(token))
	s.mu.Lock()
	delete(s.sessions, hash)
	s.mu.Unlock()
}

func (s *Service) createSession(user User) (*Session, error) {
	token, err := randomToken(32)
	if err != nil {
		return nil, err
	}
	csrfToken, err := randomToken(24)
	if err != nil {
		return nil, err
	}
	expiresAt := s.now().UTC().Add(sessionLifetime)
	stored := storedSession{TokenHash: sha256.Sum256([]byte(token)), CSRFToken: csrfToken, UserID: user.ID, ExpiresAt: expiresAt}
	s.mu.Lock()
	s.sessions[stored.TokenHash] = stored
	s.mu.Unlock()
	return &Session{Token: token, CSRFToken: csrfToken, User: publicUser(user), ExpiresAt: expiresAt}, nil
}

func CurrentTOTP(secret string, now time.Time) (string, error) {
	secret = strings.ToUpper(strings.ReplaceAll(strings.TrimSpace(secret), " ", ""))
	key, err := base32.StdEncoding.WithPadding(base32.NoPadding).DecodeString(secret)
	if err != nil {
		return "", fmt.Errorf("decode TOTP secret: %w", err)
	}
	counter := uint64(now.Unix() / 30)
	buffer := make([]byte, 8)
	binary.BigEndian.PutUint64(buffer, counter)
	mac := hmac.New(sha1.New, key) // #nosec G401 -- RFC 6238 TOTP requires HMAC-SHA1 interoperability.
	_, _ = mac.Write(buffer)
	sum := mac.Sum(nil)
	offset := sum[len(sum)-1] & 0x0f
	value := (uint32(sum[offset])&0x7f)<<24 |
		uint32(sum[offset+1])<<16 |
		uint32(sum[offset+2])<<8 |
		uint32(sum[offset+3])
	return fmt.Sprintf("%06d", value%1_000_000), nil
}

func validTOTP(secret, code string, now time.Time) bool {
	if len(code) != 6 {
		return false
	}
	for delta := -1; delta <= 1; delta++ {
		expected, err := CurrentTOTP(secret, now.Add(time.Duration(delta)*30*time.Second))
		if err == nil && hmac.Equal([]byte(expected), []byte(code)) {
			return true
		}
	}
	return false
}

func publicUser(user User) PublicUser {
	return PublicUser{ID: user.ID, Name: user.Name, Email: user.Email, Role: user.Role, BranchScope: append([]string(nil), user.BranchScope...), MFAEnabled: user.MFAEnabled, Active: user.Active}
}

func normalizeEmail(value string) string { return strings.ToLower(strings.TrimSpace(value)) }

// --- Staff management ---

type CreateStaffInput struct {
	Name        string   `json:"name"`
	Email       string   `json:"email"`
	Password    string   `json:"password"`
	Role        gym.Role `json:"role"`
	BranchScope []string `json:"branchScope"`
}

type UpdateStaffInput struct {
	Name        *string   `json:"name,omitempty"`
	Role        *gym.Role `json:"role,omitempty"`
	BranchScope *[]string `json:"branchScope,omitempty"`
	Active      *bool     `json:"active,omitempty"`
}

// HasRole reports whether any user holds the given role (e.g. to detect whether
// a superadmin has been provisioned yet).
func (s *Service) HasRole(ctx context.Context, role gym.Role) (bool, error) {
	users, err := s.users.ListUsers(ctx)
	if err != nil {
		return false, err
	}
	for _, user := range users {
		if user.Role == role {
			return true, nil
		}
	}
	return false, nil
}

// LookupUser returns the public view of a single user by id, for other modules
// that reference staff (e.g. shift assignment) without importing the store.
func (s *Service) LookupUser(ctx context.Context, id string) (PublicUser, bool, error) {
	user, found, err := s.users.GetUserByID(ctx, id)
	if err != nil || !found {
		return PublicUser{}, found, err
	}
	return publicUser(user), true, nil
}

func (s *Service) ListUsers(ctx context.Context) ([]PublicUser, error) {
	users, err := s.users.ListUsers(ctx)
	if err != nil {
		return nil, err
	}
	result := make([]PublicUser, 0, len(users))
	for _, user := range users {
		result = append(result, publicUser(user))
	}
	sort.Slice(result, func(i, j int) bool { return strings.ToLower(result[i].Name) < strings.ToLower(result[j].Name) })
	return result, nil
}

func (s *Service) CreateStaff(ctx context.Context, input CreateStaffInput) (PublicUser, error) {
	if strings.TrimSpace(input.Name) == "" || strings.TrimSpace(input.Email) == "" {
		return PublicUser{}, ErrInvalidInput
	}
	if !validRoles[input.Role] {
		return PublicUser{}, ErrInvalidRole
	}
	hash, err := PasswordHash(input.Password)
	if err != nil {
		return PublicUser{}, ErrInvalidInput
	}
	user := User{
		ID:           newUserID(),
		Name:         strings.TrimSpace(input.Name),
		Email:        normalizeEmail(input.Email),
		PasswordHash: hash,
		Role:         input.Role,
		BranchScope:  normalizeScope(input.BranchScope),
		Active:       true,
	}
	if err := s.users.CreateUser(ctx, user); err != nil {
		return PublicUser{}, err
	}
	return publicUser(user), nil
}

func (s *Service) UpdateStaff(ctx context.Context, id string, input UpdateStaffInput) (PublicUser, error) {
	user, found, err := s.users.GetUserByID(ctx, id)
	if err != nil {
		return PublicUser{}, err
	}
	if !found {
		return PublicUser{}, ErrUserNotFound
	}
	if input.Name != nil {
		name := strings.TrimSpace(*input.Name)
		if name == "" {
			return PublicUser{}, ErrInvalidInput
		}
		user.Name = name
	}
	if input.Role != nil {
		if !validRoles[*input.Role] {
			return PublicUser{}, ErrInvalidRole
		}
		user.Role = *input.Role
	}
	if input.BranchScope != nil {
		user.BranchScope = normalizeScope(*input.BranchScope)
	}
	if input.Active != nil {
		user.Active = *input.Active
	}
	if err := s.users.UpdateUser(ctx, user); err != nil {
		return PublicUser{}, err
	}
	return publicUser(user), nil
}

func (s *Service) SetStaffPassword(ctx context.Context, id, password string) error {
	user, found, err := s.users.GetUserByID(ctx, id)
	if err != nil {
		return err
	}
	if !found {
		return ErrUserNotFound
	}
	hash, err := PasswordHash(password)
	if err != nil {
		return ErrInvalidInput
	}
	user.PasswordHash = hash
	return s.users.UpdateUser(ctx, user)
}

// EnableMFA generates a fresh TOTP secret for the user, enables MFA, and returns
// the secret and otpauth provisioning URI once for the authenticator app.
func (s *Service) EnableMFA(ctx context.Context, id string) (secret, otpauthURL string, err error) {
	user, found, err := s.users.GetUserByID(ctx, id)
	if err != nil {
		return "", "", err
	}
	if !found {
		return "", "", ErrUserNotFound
	}
	secret, err = randomBase32Secret()
	if err != nil {
		return "", "", err
	}
	user.MFASecret = secret
	user.MFAEnabled = true
	if err := s.users.UpdateUser(ctx, user); err != nil {
		return "", "", err
	}
	otpauthURL = fmt.Sprintf("otpauth://totp/GymOps:%s?secret=%s&issuer=GymOps&digits=6&period=30", url.PathEscape(user.Email), secret)
	return secret, otpauthURL, nil
}

func (s *Service) DisableMFA(ctx context.Context, id string) error {
	user, found, err := s.users.GetUserByID(ctx, id)
	if err != nil {
		return err
	}
	if !found {
		return ErrUserNotFound
	}
	user.MFAEnabled = false
	user.MFASecret = ""
	return s.users.UpdateUser(ctx, user)
}

func normalizeScope(scope []string) []string {
	result := make([]string, 0, len(scope))
	seen := make(map[string]bool)
	for _, value := range scope {
		trimmed := strings.TrimSpace(value)
		if trimmed == "" || seen[trimmed] {
			continue
		}
		seen[trimmed] = true
		result = append(result, trimmed)
	}
	return result
}

func newUserID() string {
	suffix, err := randomToken(6)
	if err != nil {
		suffix = fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return "user-" + suffix
}

func randomBase32Secret() (string, error) {
	buffer := make([]byte, 20)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return base32.StdEncoding.WithPadding(base32.NoPadding).EncodeToString(buffer), nil
}

func randomToken(bytes int) (string, error) {
	buffer := make([]byte, bytes)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buffer), nil
}
