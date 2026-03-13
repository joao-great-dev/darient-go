package domain

import (
	"time"

	"github.com/google/uuid"
)

type Client struct {
	ID        uuid.UUID
	FullName  string
	Email     string
	BirthDate time.Time
	Country   string
	CreatedAt time.Time
}

type CreateClientInput struct {
	FullName  string
	Email     string
	BirthDate time.Time
	Country   string
}

type UpdateClientInput struct {
	FullName  *string
	Email     *string
	BirthDate *time.Time
	Country   *string
}
