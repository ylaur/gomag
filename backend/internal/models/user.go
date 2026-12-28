package models

import "time"

// Rolurile din baza. Guest nu apare aici: guest = cerere fara cont.
const (
	RoleCustomer = "customer"
	RoleAdmin    = "admin"
)

const (
	StatusActive  = "active"
	StatusBlocked = "blocked"
)

// User corespunde tabelului users (GORM pune singur numele la plural).
type User struct {
	ID           int64     `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"` // nu iese niciodata in JSON
	FirstName    string    `json:"first_name"`
	LastName     string    `json:"last_name"`
	Phone        *string   `json:"phone"` // pointer, pentru ca poate fi NULL
	Bio          string    `json:"bio"`
	AvatarURL    *string   `json:"avatar_url"`
	IsPublic     bool      `json:"is_public"`
	Role         string    `json:"role"`
	Status       string    `json:"status"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

func (u *User) IsAdmin() bool {
	return u.Role == RoleAdmin
}
