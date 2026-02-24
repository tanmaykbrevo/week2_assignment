package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

type HashRecord struct {
	ID        primitive.ObjectID `bson:"_id,omitempty" json:"id"`
	Input     string             `bson:"input"         json:"input"`
	Hash      string             `bson:"hash"          json:"hash"`
	CreatedAt time.Time          `bson:"created_at"    json:"created_at"`
}
