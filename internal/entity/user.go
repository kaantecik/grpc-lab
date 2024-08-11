package entity

import (
	"github.com/oklog/ulid/v2"
	"gorm.io/gorm"
)

type (
	User struct {
		ID         ulid.ULID `json:"id" db:"id"`
		FirstName  string    `json:"first_name" db:"first_name"`
		LastName   string    `json:"last_name" db:"last_name"`
		Email      string    `json:"email" db:"email"`
		Password   string    `json:"password" db:"password"`
		IsVerified bool      `json:"is_verified" db:"is_verified"`

		gorm.Model
	}
)
