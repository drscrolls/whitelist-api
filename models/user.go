package models

import (
	"time"

	"go.mongodb.org/mongo-driver/bson/primitive"
)

// User represents the whitelisted entity schema
type User struct {
	ID         primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	FullName   string             `bson:"full_name" json:"full_name" binding:"required"`
	MSISDN     string             `bson:"msisdn" json:"msisdn" binding:"required"`
	ExpiryDate time.Time          `bson:"expiry_date" json:"expiry_date" binding:"required"`
	CreatedAt  time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt  time.Time          `bson:"updated_at" json:"updated_at"`
}
