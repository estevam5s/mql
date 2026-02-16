package auth

import (
	"crypto/sha256"
	"crypto/subtle"
	"encoding/base64"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"os"
	"path"
	"strings"
	"sync"
	"time"
)

var (
	ErrInvalidCredentials = errors.New("credenciais inválidas")
	ErrUserExists         = errors.New("usuário já existe")
	ErrUserNotFound       = errors.New("usuário não encontrado")
	ErrInsufficientPriv   = errors.New("privilégios insuficientes")
	ErrTokenExpired       = errors.New("token expirado")
	ErrInvalidToken       = errors.New("token inválido")
)

type User struct {
	Username     string
	PasswordHash string
	Roles        []string
	CreatedAt    time.Time
	LastLogin    time.Time
}

type Role struct {
	Name        string
	Permissions []Permission
}

type Permission struct {
	Resource   string
	Actions    []string
	Collection string
}

type AuthManager struct {
	mu           sync.RWMutex
	users        map[string]*User
	roles        map[string]*Role
	tokens       map[string]*Token
	dataDir      string
	tokenExpiry  time.Duration
}

type Token struct {
	Username  string
	ExpiresAt time.Time
	Roles     []string
}

type TokenClaims struct {
	Username string   `json:"username"`
	Roles    []string `json:"roles"`
	Expiry   int64    `json:"expiry"`
}

func NewAuthManager(dataDir string) (*AuthManager, error) {
	if err := os.MkdirAll(dataDir, 0755); err != nil {
		return nil, err
	}

	am := &AuthManager{
		users:       make(map[string]*User),
		roles:       make(map[string]*Role),
		tokens:      make(map[string]*Token),
		dataDir:     dataDir,
		tokenExpiry: 24 * time.Hour,
	}

	if err := am.loadUsers(); err != nil && !os.IsNotExist(err) {
		return nil, err
	}

	am.initDefaultRoles()

	return am, nil
}

func (am *AuthManager) initDefaultRoles() {
	am.roles["admin"] = &Role{
		Name: "admin",
		Permissions: []Permission{
			{Resource: "*", Actions: []string{"*"}},
		},
	}

	am.roles["read"] = &Role{
		Name: "read",
		Permissions: []Permission{
			{Resource: "*", Actions: []string{"find", "select"}},
		},
	}

	am.roles["write"] = &Role{
		Name: "write",
		Permissions: []Permission{
			{Resource: "*", Actions: []string{"find", "select", "insert", "update", "delete"}},
		},
	}
}

func (am *AuthManager) CreateUser(username, password string, roles []string) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	if _, exists := am.users[username]; exists {
		return ErrUserExists
	}

	for _, role := range roles {
		if _, exists := am.roles[role]; !exists {
			return fmt.Errorf("role '%s' não existe", role)
		}
	}

	user := &User{
		Username:     username,
		PasswordHash: am.hashPassword(password),
		Roles:        roles,
		CreatedAt:    time.Now(),
	}

	am.users[username] = user
	am.saveUsers()

	return nil
}

func (am *AuthManager) Authenticate(username, password string) (string, error) {
	am.mu.RLock()
	user, exists := am.users[username]
	am.mu.RUnlock()

	if !exists {
		return "", ErrInvalidCredentials
	}

	hash := am.hashPassword(password)
	if subtle.ConstantTimeCompare([]byte(user.PasswordHash), []byte(hash)) != 1 {
		return "", ErrInvalidCredentials
	}

	am.mu.Lock()
	user.LastLogin = time.Now()
	am.mu.Unlock()

	token, err := am.generateToken(username, user.Roles)
	if err != nil {
		return "", err
	}

	return token, nil
}

func (am *AuthManager) ValidateToken(tokenString string) (*TokenClaims, error) {
	am.mu.RLock()
	token, exists := am.tokens[tokenString]
	am.mu.RUnlock()

	if !exists {
		return nil, ErrInvalidToken
	}

	if time.Now().After(token.ExpiresAt) {
		am.mu.Lock()
		delete(am.tokens, tokenString)
		am.mu.Unlock()
		return nil, ErrTokenExpired
	}

	return &TokenClaims{
		Username: token.Username,
		Roles:    token.Roles,
		Expiry:   token.ExpiresAt.Unix(),
	}, nil
}

func (am *AuthManager) RevokeToken(tokenString string) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	if _, exists := am.tokens[tokenString]; !exists {
		return ErrInvalidToken
	}

	delete(am.tokens, tokenString)
	return nil
}

func (am *AuthManager) CheckPermission(username, resource, action string) error {
	am.mu.RLock()
	user, exists := am.users[username]
	am.mu.RUnlock()

	if !exists {
		return ErrUserNotFound
	}

	for _, roleName := range user.Roles {
		role, ok := am.roles[roleName]
		if !ok {
			continue
		}

		for _, perm := range role.Permissions {
			if perm.Resource == "*" || perm.Resource == resource {
				for _, permAction := range perm.Actions {
					if permAction == "*" || permAction == action {
						return nil
					}
				}
			}
		}
	}

	return ErrInsufficientPriv
}

func (am *AuthManager) GrantRole(username, roleName string) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	user, exists := am.users[username]
	if !exists {
		return ErrUserNotFound
	}

	if _, exists := am.roles[roleName]; !exists {
		return fmt.Errorf("role '%s' não existe", roleName)
	}

	for _, r := range user.Roles {
		if r == roleName {
			return nil
		}
	}

	user.Roles = append(user.Roles, roleName)
	am.saveUsers()

	return nil
}

func (am *AuthManager) RevokeRole(username, roleName string) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	user, exists := am.users[username]
	if !exists {
		return ErrUserNotFound
	}

	newRoles := make([]string, 0)
	for _, r := range user.Roles {
		if r != roleName {
			newRoles = append(newRoles, r)
		}
	}

	user.Roles = newRoles
	am.saveUsers()

	return nil
}

func (am *AuthManager) hashPassword(password string) string {
	hash := sha256.Sum256([]byte(password))
	return base64.StdEncoding.EncodeToString(hash[:])
}

func (am *AuthManager) generateToken(username string, roles []string) (string, error) {
	token := &Token{
		Username:  username,
		ExpiresAt: time.Now().Add(am.tokenExpiry),
		Roles:     roles,
	}

	tokenString := base64.StdEncoding.EncodeToString([]byte(fmt.Sprintf("%s:%d", username, time.Now().UnixNano())))

	am.mu.Lock()
	am.tokens[tokenString] = token
	am.mu.Unlock()

	return tokenString, nil
}

func (am *AuthManager) loadUsers() error {
	filepath := path.Join(am.dataDir, "users.json")
	file, err := os.Open(filepath)
	if err != nil {
		return err
	}
	defer file.Close()

	data, err := io.ReadAll(file)
	if err != nil {
		return err
	}

	var users map[string]*User
	if err := json.Unmarshal(data, &users); err != nil {
		return err
	}

	am.mu.Lock()
	am.users = users
	am.mu.Unlock()

	return nil
}

func (am *AuthManager) saveUsers() error {
	filepath := path.Join(am.dataDir, "users.json")

	am.mu.RLock()
	data, err := json.Marshal(am.users)
	am.mu.RUnlock()

	if err != nil {
		return err
	}

	return os.WriteFile(filepath, data, 0644)
}

func (am *AuthManager) ListUsers() []string {
	am.mu.RLock()
	defer am.mu.RUnlock()

	users := make([]string, 0, len(am.users))
	for username := range am.users {
		users = append(users, username)
	}

	return users
}

func (am *AuthManager) DeleteUser(username string) error {
	am.mu.Lock()
	defer am.mu.Unlock()

	if _, exists := am.users[username]; !exists {
		return ErrUserNotFound
	}

	delete(am.users, username)
	am.saveUsers()

	return nil
}

type RBAC struct {
	auth *AuthManager
}

func NewRBAC(auth *AuthManager) *RBAC {
	return &RBAC{auth: auth}
}

func (r *RBAC) Can(username, action, resource string) bool {
	return r.auth.CheckPermission(username, resource, action) == nil
}

var _ = strings.TrimSpace
