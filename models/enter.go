package models

import (
	"time"
)

type Models struct {
	ID        uint `gorm:"primaryKey" json:"id"`
	CreatedAt time.Time
	UpdatedAt time.Time
}

type IDRequest struct {
	ID uint `json:"id" form:"id" uri:"id"`
}

type RemoveRequest struct {
	IDList []uint `json:"IDList"`
}

type OptionResponse[T any] struct {
	Label string `json:"label"`
	Value T      `json:"value"`
}
