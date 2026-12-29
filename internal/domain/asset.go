package domain

import (
	"errors"

	"github.com/google/uuid"
)

var ErrNotFound = errors.New("asset not found")

type Asset struct {
	ID          string `json:"id" bson:"_id"`
	Name        string `json:"name" bson:"name"`
	Category    string `json:"category" bson:"category"`
	Description string `json:"description" bson:"description"`
}

func NewAsset(name, category, description string) Asset {
	return Asset{
		ID:          uuid.NewString(),
		Name:        name,
		Category:    category,
		Description: description,
	}
}
