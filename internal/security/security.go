package security

import (
	"crypto/sha256"
	"encoding/hex"
	"fmt"
	"strings"
	"time"
)

type User struct {
	Username     string
	PasswordHash string
	Roles        []string
	CreatedAt    time.Time
	LastLogin    time.Time
	IsActive     bool
}

type Role struct {
	Name        string
	Permissions []string
}

type Permission struct {
	Resource   string
	Actions    []string
}

type Authenticator struct {
	users     map[string]*User
	roles     map[string]*Role
	jwtSecret string
}

func NewAuthenticator(secret string) *Authenticator {
	return &Authenticator{
		users:     make(map[string]*User),
		roles:     make(map[string]*Role),
		jwtSecret: secret,
	}
}

func (a *Authenticator) CreateUser(username, password string, roles []string) error {
	if _, exists := a.users[username]; exists {
		return fmt.Errorf("user %s already exists", username)
	}

	hash := hashPassword(password)
	a.users[username] = &User{
		Username:     username,
		PasswordHash: hash,
		Roles:        roles,
		CreatedAt:    time.Now(),
		IsActive:     true,
	}

	return nil
}

func (a *Authenticator) Authenticate(username, password string) (*User, error) {
	user, exists := a.users[username]
	if !exists {
		return nil, fmt.Errorf("invalid credentials")
	}

	if !user.IsActive {
		return nil, fmt.Errorf("user is inactive")
	}

	hash := hashPassword(password)
	if user.PasswordHash != hash {
		return nil, fmt.Errorf("invalid credentials")
	}

	user.LastLogin = time.Now()
	return user, nil
}

func (a *Authenticator) CreateRole(name string, permissions []string) error {
	if _, exists := a.roles[name]; exists {
		return fmt.Errorf("role %s already exists", name)
	}

	a.roles[name] = &Role{
		Name:        name,
		Permissions: permissions,
	}

	return nil
}

func (a *Authenticator) HasPermission(user *User, resource, action string) bool {
	for _, roleName := range user.Roles {
		role, exists := a.roles[roleName]
		if !exists {
			continue
		}

		for _, perm := range role.Permissions {
			if perm == "*" {
				return true
			}

			parts := parsePermission(perm)
			if parts.resource == resource {
				for _, a := range parts.actions {
					if a == action || a == "*" {
						return true
					}
				}
			}
		}
	}

	return false
}

func (a *Authenticator) GrantRole(username, role string) error {
	user, exists := a.users[username]
	if !exists {
		return fmt.Errorf("user not found")
	}

	user.Roles = append(user.Roles, role)
	return nil
}

func (a *Authenticator) RevokeRole(username, role string) error {
	user, exists := a.users[username]
	if !exists {
		return fmt.Errorf("user not found")
	}

	for i, r := range user.Roles {
		if r == role {
			user.Roles = append(user.Roles[:i], user.Roles[i+1:]...)
			return nil
		}
	}

	return fmt.Errorf("role not found")
}

func hashPassword(password string) string {
	hash := sha256.Sum256([]byte(password))
	return hex.EncodeToString(hash[:])
}

func parsePermission(perm string) parsedPerm {
	var pp parsedPerm
	current := ""
	
	for _, c := range perm {
		if c == ':' {
			pp.resource = current
			current = ""
		} else {
			current += string(c)
		}
	}
	
	pp.actions = strings.Split(current, ",")
	
	return pp
}

type parsedPerm struct {
	resource string
	actions  []string
}

var _ = fmt.Sprintf("")
