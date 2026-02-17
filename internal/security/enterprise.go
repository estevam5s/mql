package security

import (
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"fmt"
	"os"
	"path"
	"strings"
	"sync"
	"time"
)

type EnterpriseRole struct {
	Name        string
	Permissions []string
	Inherits    []string
	Description string
	CreatedAt   time.Time
	UpdatedAt   time.Time
}

type EnterpriseUser struct {
	Username     string
	PasswordHash string
	Salt         string
	Roles        []string
	Email        string
	Active       bool
	LastLogin    time.Time
	CreatedAt    time.Time
	UpdatedAt    time.Time
	Attributes   map[string]interface{}
}

type AuditEntry struct {
	ID          string    `json:"id"`
	Timestamp   time.Time `json:"timestamp"`
	User        string    `json:"user"`
	Action      string    `json:"action"`
	Resource    string    `json:"resource"`
	Collection  string    `json:"collection,omitempty"`
	Database    string    `json:"database,omitempty"`
	Result      string    `json:"result"`
	IPAddress   string    `json:"ip_address"`
	UserAgent   string    `json:"user_agent"`
	Details     string    `json:"details,omitempty"`
	Duration    int64     `json:"duration_ms"`
}

type PolicyRule struct {
	Effect      string
	Principals  []string
	Resources   []string
	Actions     []string
	Conditions  map[string]interface{}
}

type SecurityPolicy struct {
	Name        string
	Description string
	Rules       []PolicyRule
	Enabled     bool
}

type EnterpriseSecurity struct {
	mu           sync.RWMutex
	users        map[string]*EnterpriseUser
	roles        map[string]*EnterpriseRole
	auditLog     []*AuditEntry
	policies     map[string]*SecurityPolicy
	dataDir      string
	sessionMgr   *EntSessionManager
	auditChan    chan *AuditEntry
}

type EntSession struct {
	ID        string
	Username  string
	CreatedAt time.Time
	ExpiresAt time.Time
	IPAddress string
	Data      map[string]interface{}
}

type EntSessionManager struct {
	mu       sync.RWMutex
	sessions map[string]*EntSession
	timeout  time.Duration
}

func NewEntSessionManager(timeout time.Duration) *EntSessionManager {
	return &EntSessionManager{
		sessions: make(map[string]*EntSession),
		timeout:  timeout,
	}
}

func NewEnterpriseSecurity(dataDir string) *EnterpriseSecurity {
	os.MkdirAll(dataDir, 0755)

	es := &EnterpriseSecurity{
		users:       make(map[string]*EnterpriseUser),
		roles:       make(map[string]*EnterpriseRole),
		auditLog:    make([]*AuditEntry, 0),
		policies:    make(map[string]*SecurityPolicy),
		dataDir:     dataDir,
		sessionMgr:  NewEntSessionManager(30 * time.Minute),
		auditChan:   make(chan *AuditEntry, 1000),
	}

	es.initDefaultRoles()
	es.initDefaultPolicies()

	go es.auditWriter()

	return es
}

func (es *EnterpriseSecurity) initDefaultRoles() {
	es.roles["admin"] = &EnterpriseRole{
		Name:        "admin",
		Permissions: []string{"*"},
		Description: "Administrator with full access",
		CreatedAt:   time.Now(),
		UpdatedAt:  time.Now(),
	}

	es.roles["writer"] = &EnterpriseRole{
		Name:        "writer",
		Permissions: []string{"read", "write", "execute"},
		Description: "User with read and write access",
		CreatedAt:   time.Now(),
		UpdatedAt:  time.Now(),
	}

	es.roles["reader"] = &EnterpriseRole{
		Name:        "reader",
		Permissions: []string{"read"},
		Description: "User with read-only access",
		CreatedAt:   time.Now(),
		UpdatedAt:  time.Now(),
	}

	es.roles["auditor"] = &EnterpriseRole{
		Name:        "auditor",
		Permissions: []string{"read", "audit"},
		Description: "User with read and audit access",
		CreatedAt:   time.Now(),
		UpdatedAt:  time.Now(),
	}
}

func (es *EnterpriseSecurity) initDefaultPolicies() {
	es.policies["default"] = &SecurityPolicy{
		Name:        "default",
		Description: "Default security policy",
		Enabled:     true,
		Rules: []PolicyRule{
			{Effect: "allow", Principals: []string{"role:admin"}, Resources: []string{"*"}, Actions: []string{"*"}},
			{Effect: "allow", Principals: []string{"role:writer"}, Resources: []string{"db:*", "collection:*"}, Actions: []string{"read", "write", "execute"}},
			{Effect: "allow", Principals: []string{"role:reader"}, Resources: []string{"db:*", "collection:read"}, Actions: []string{"read"}},
		},
	}
}

func (es *EnterpriseSecurity) CreateUser(username, password, email string, roles []string) error {
	es.mu.Lock()
	defer es.mu.Unlock()

	if _, exists := es.users[username]; exists {
		return fmt.Errorf("usuário '%s' já existe", username)
	}

	salt := entGenerateSalt()
	passwordHash := entHashPassword(password, salt)

	user := &EnterpriseUser{
		Username:     username,
		PasswordHash: passwordHash,
		Salt:         salt,
		Roles:        roles,
		Email:        email,
		Active:       true,
		CreatedAt:    time.Now(),
		UpdatedAt:    time.Now(),
		Attributes:   make(map[string]interface{}),
	}

	es.users[username] = user
	es.saveUser(user)

	return nil
}

func (es *EnterpriseSecurity) Authenticate(username, password string) (*EnterpriseUser, error) {
	es.mu.RLock()
	user, exists := es.users[username]
	es.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("usuário ou senha inválidos")
	}

	if !user.Active {
		return nil, fmt.Errorf("usuário inativo")
	}

	passwordHash := entHashPassword(password, user.Salt)
	if passwordHash != user.PasswordHash {
		return nil, fmt.Errorf("usuário ou senha inválidos")
	}

	es.mu.Lock()
	user.LastLogin = time.Now()
	es.mu.Unlock()

	return user, nil
}

func (es *EnterpriseSecurity) CreateSession(username, ipAddress string) (*EntSession, error) {
	es.mu.RLock()
	user, exists := es.users[username]
	es.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("usuário não encontrado")
	}

	if !user.Active {
		return nil, fmt.Errorf("usuário inativo")
	}

	session := &EntSession{
		ID:        entGenerateSessionID(),
		Username:  username,
		CreatedAt: time.Now(),
		ExpiresAt: time.Now().Add(es.sessionMgr.timeout),
		IPAddress: ipAddress,
		Data:      make(map[string]interface{}),
	}

	es.sessionMgr.sessions[session.ID] = session

	return session, nil
}

func (es *EnterpriseSecurity) ValidateSession(sessionID string) (*EntSession, error) {
	es.sessionMgr.mu.RLock()
	session, exists := es.sessionMgr.sessions[sessionID]
	es.sessionMgr.mu.RUnlock()

	if !exists {
		return nil, fmt.Errorf("sessão inválida")
	}

	if time.Now().After(session.ExpiresAt) {
		es.sessionMgr.mu.Lock()
		delete(es.sessionMgr.sessions, sessionID)
		es.sessionMgr.mu.Unlock()
		return nil, fmt.Errorf("sessão expirada")
	}

	return session, nil
}

func (es *EnterpriseSecurity) DestroySession(sessionID string) error {
	es.sessionMgr.mu.Lock()
	defer es.sessionMgr.mu.Unlock()

	if _, exists := es.sessionMgr.sessions[sessionID]; !exists {
		return fmt.Errorf("sessão não encontrada")
	}

	delete(es.sessionMgr.sessions, sessionID)
	return nil
}

func (es *EnterpriseSecurity) CheckPermission(username, permission, resource string) bool {
	es.mu.RLock()
	user, exists := es.users[username]
	es.mu.RUnlock()

	if !exists || !user.Active {
		return false
	}

	for _, roleName := range user.Roles {
		role, ok := es.roles[roleName]
		if !ok {
			continue
		}

		for _, perm := range role.Permissions {
			if perm == "*" || perm == permission {
				return true
			}
		}
	}

	return false
}

func (es *EnterpriseSecurity) CreateRole(name string, permissions []string, inherits []string, description string) error {
	es.mu.Lock()
	defer es.mu.Unlock()

	if _, exists := es.roles[name]; exists {
		return fmt.Errorf("papel '%s' já existe", name)
	}

	role := &EnterpriseRole{
		Name:        name,
		Permissions: permissions,
		Inherits:    inherits,
		Description: description,
		CreatedAt:   time.Now(),
		UpdatedAt:  time.Now(),
	}

	es.roles[name] = role
	return nil
}

func (es *EnterpriseSecurity) Audit(action, resource, collection, database, result, details, userAgent string, duration int64) {
	entry := &AuditEntry{
		ID:         entGenerateAuditID(),
		Timestamp:  time.Now(),
		User:       "system",
		Action:     action,
		Resource:   resource,
		Collection: collection,
		Database:   database,
		Result:     result,
		Details:    details,
		UserAgent:  userAgent,
		Duration:   duration,
	}

	es.auditChan <- entry
}

func (es *EnterpriseSecurity) auditWriter() {
	for entry := range es.auditChan {
		es.mu.Lock()
		es.auditLog = append(es.auditLog, entry)
		if len(es.auditLog) > 10000 {
			es.auditLog = es.auditLog[len(es.auditLog)-10000:]
		}
		es.mu.Unlock()

		es.saveAuditEntry(entry)
	}
}

func (es *EnterpriseSecurity) GetAuditLog(filter map[string]interface{}) []*AuditEntry {
	es.mu.RLock()
	defer es.mu.RUnlock()

	results := make([]*AuditEntry, 0)

	for _, entry := range es.auditLog {
		if filter == nil {
			results = append(results, entry)
			continue
		}

		match := true
		for key, val := range filter {
			switch key {
			case "user":
				if entry.User != val.(string) {
					match = false
				}
			case "action":
				if entry.Action != val.(string) {
					match = false
				}
			case "result":
				if entry.Result != val.(string) {
					match = false
				}
			}
		}

		if match {
			results = append(results, entry)
		}
	}

	return results
}

func (es *EnterpriseSecurity) CreatePolicy(name string, rules []PolicyRule, description string) error {
	es.mu.Lock()
	defer es.mu.Unlock()

	policy := &SecurityPolicy{
		Name:        name,
		Description: description,
		Rules:       rules,
		Enabled:     true,
	}

	es.policies[name] = policy
	return nil
}

func (es *EnterpriseSecurity) EvaluatePolicy(policyName, user, action, resource string) bool {
	es.mu.RLock()
	policy, ok := es.policies[policyName]
	es.mu.RUnlock()

	if !ok || !policy.Enabled {
		return false
	}

	for _, rule := range policy.Rules {
		if !entMatchPrincipal(rule.Principals, user, es) {
			continue
		}
		if !entMatchResource(rule.Resources, resource) {
			continue
		}
		if !entMatchAction(rule.Actions, action) {
			continue
		}

		return rule.Effect == "allow"
	}

	return false
}

func entMatchPrincipal(principals []string, user string, es *EnterpriseSecurity) bool {
	for _, p := range principals {
		if p == "*" || p == user {
			return true
		}
		if strings.HasPrefix(p, "role:") {
			role := strings.TrimPrefix(p, "role:")
			es.mu.RLock()
			u, exists := es.users[user]
			es.mu.RUnlock()
			if exists {
				for _, r := range u.Roles {
					if r == role {
						return true
					}
				}
			}
		}
	}
	return false
}

func entMatchResource(resources []string, resource string) bool {
	for _, r := range resources {
		if r == "*" || r == resource {
			return true
		}
	}
	return false
}

func entMatchAction(actions []string, action string) bool {
	for _, a := range actions {
		if a == "*" || a == action {
			return true
		}
	}
	return false
}

func (es *EnterpriseSecurity) saveUser(user *EnterpriseUser) {
	userFile := path.Join(es.dataDir, "users", user.Username+".json")
	os.MkdirAll(path.Dir(userFile), 0755)
	data, _ := json.Marshal(user)
	os.WriteFile(userFile, data, 0644)
}

func (es *EnterpriseSecurity) saveAuditEntry(entry *AuditEntry) {
	auditDir := path.Join(es.dataDir, "audit")
	os.MkdirAll(auditDir, 0755)

	dateStr := entry.Timestamp.Format("2006-01-02")
	auditFile := path.Join(auditDir, dateStr+".json")

	var entries []*AuditEntry
	if data, err := os.ReadFile(auditFile); err == nil {
		json.Unmarshal(data, &entries)
	}

	entries = append(entries, entry)
	data, _ := json.Marshal(entries)
	os.WriteFile(auditFile, data, 0644)
}

func (es *EnterpriseSecurity) GetUsers() []*EnterpriseUser {
	es.mu.RLock()
	defer es.mu.RUnlock()

	users := make([]*EnterpriseUser, 0, len(es.users))
	for _, user := range es.users {
		users = append(users, user)
	}
	return users
}

func (es *EnterpriseSecurity) GetRoles() []*EnterpriseRole {
	es.mu.RLock()
	defer es.mu.RUnlock()

	roles := make([]*EnterpriseRole, 0, len(es.roles))
	for _, role := range es.roles {
		roles = append(roles, role)
	}
	return roles
}

func entGenerateSalt() string {
	hash := sha256.Sum256([]byte(time.Now().String()))
	return hex.EncodeToString(hash[:16])
}

func entHashPassword(password, salt string) string {
	hash := sha256.Sum256([]byte(password + salt))
	return hex.EncodeToString(hash[:])
}

func entGenerateSessionID() string {
	hash := sha256.Sum256([]byte(time.Now().String() + "session"))
	return hex.EncodeToString(hash[:])
}

func entGenerateAuditID() string {
	hash := sha256.Sum256([]byte(time.Now().String() + "audit"))
	return hex.EncodeToString(hash[:16])
}
