package domain

import (
	"errors"
	"time"

	"github.com/google/uuid"
)

var ErrNotFound = errors.New("asset not found")

type Asset struct {
	ID          string    `json:"id" bson:"_id"`
	TagNumber   string    `json:"tagNumber" bson:"tagNumber"`
	Name        string    `json:"name" bson:"name"`
	Category    string    `json:"category" bson:"category"`
	Description string    `json:"description" bson:"description"`
	CreatedAt   time.Time `json:"createdAt" bson:"createdAt"`
	UpdatedAt   time.Time `json:"updatedAt" bson:"updatedAt"`
}

func NewAsset(tagNumber, name, category, description string) Asset {
	return Asset{
		ID:          uuid.NewString(),
		TagNumber:   tagNumber,
		Name:        name,
		Category:    category,
		Description: description,
		CreatedAt:   time.Now(),
		UpdatedAt:   time.Now(),
	}
}
