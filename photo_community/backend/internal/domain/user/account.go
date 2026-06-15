package user

import (
	"time"

	"github.com/golang-jwt/jwt/v5"
)

const (
	StatusActive         = 1
	InitialPointsBalance = 10000
)

type Account struct {
	ID            int64     `json:"id,string"`
	Username      string    `json:"username"`
	PasswordHash  string    `json:"-"`
	Status        int       `json:"status"`
	PointsBalance int64     `json:"points_balance,string"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type Claims struct {
	UserID   int64  `json:"user_id,string"`
	Username string `json:"username"`
	jwt.RegisteredClaims
}
