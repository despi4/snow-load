package domain

import (
	"errors"
	"time"
)

type Task struct {
	ID        uint64
	LoadType  string
	District  string
	ToAddress string
	Status    string
	Timeout   time.Duration
}

const (
	MEDICAL_KIT   = "medical_kit"
	BATTERY       = "battery"
	DOCUMENT      = "document"
	FOOD_DELIVERY = "food_delivery"
	TOOL          = "tool"
	FRAGILE_GOODS = "fragile_goods"

	PENDING   = "pending"
	ACCEPTED  = "accepted"
	COMPLETED = "completed"
	FAILED    = "failed"
	CANCELED  = "canceled"
	REJECTED  = "rejected"
)

var (
	ErrInvalidTaskID      = errors.New("invalid task id")
	ErrInvalidLoadType    = errors.New("invalid load type")
	ErrEmptyDistrict      = errors.New("empty district")
	ErrEmptyAddress       = errors.New("empty address")
	ErrInvalidTaskTimeout = errors.New("invalid task timeout")
)
