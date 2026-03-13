package domain

import "github.com/google/uuid"

type BankType string

const (
	BankTypePrivate   BankType = "PRIVATE"
	BankTypeGovernment BankType = "GOVERNMENT"
)

type Bank struct {
	ID   uuid.UUID
	Name string
	Type BankType
}

type CreateBankInput struct {
	Name string
	Type BankType
}

type UpdateBankInput struct {
	Name *string
	Type *BankType
}
