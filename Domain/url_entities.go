package domain

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type ShortLink struct {
	ID          primitive.ObjectID `json:"id,omitempty" bson:"_id,omitempty"`
	OriginalURL string             `json:"original_url" bson:"original_url"`
	ShortCode   string             `json:"short_code" bson:"short_code"`
	CreatedAt   time.Time          `json:"created_at" bson:"created_at"`
	CountClick  int                `json:"count_click" bson:"count_click"`
}
