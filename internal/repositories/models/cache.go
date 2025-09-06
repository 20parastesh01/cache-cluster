package models

import "time"

type Cache struct {
	Key         string      `json:"key" validate:"required"`
	Value       interface{} `json:"value" validate:"required"`
	ContentType string      `json:"content_type" validate:"required"`
	CreatedAt   time.Time   `json:"created_at" validate:"required"`
}
