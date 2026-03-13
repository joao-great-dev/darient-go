package domain

import (
	"time"

	"github.com/google/uuid"
)

type CreditStatus string

const (
	CreditStatusPending  CreditStatus = "PENDING"
	CreditStatusApproved CreditStatus = "APPROVED"
	CreditStatusRejected CreditStatus = "REJECTED"
)

type CreditType string

const (
	CreditTypeAuto       CreditType = "AUTO"
	CreditTypeMortgage   CreditType = "MORTGAGE"
	CreditTypeCommercial CreditType = "COMMERCIAL"
)

type Credit struct {
	ID         uuid.UUID
	ClientID   uuid.UUID
	BankID     uuid.UUID
	MinPayment float64
	MaxPayment float64
	TermMonths int
	CreditType CreditType
	CreatedAt  time.Time
	Status     CreditStatus
}

type CreateCreditInput struct {
	ClientID   uuid.UUID
	BankID     uuid.UUID
	MinPayment float64
	MaxPayment float64
	TermMonths int
	CreditType CreditType
}
