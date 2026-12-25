package auth

import (
	"crypto/rand"
	"encoding/hex"
)

type Role string

const (
	RoleResident Role = "resident"
	RoleAdmin    Role = "admin"
)

type Account struct {
	ID           string
	Email        string
	PasswordHash []byte
	Role         Role
	ResidentID   string
}

func (account Account) IsAdmin() bool {
	return account.Role == RoleAdmin
}

func randomHex(n int) string {
	b := make([]byte, n)
	_, _ = rand.Read(b)
	return hex.EncodeToString(b)
}
