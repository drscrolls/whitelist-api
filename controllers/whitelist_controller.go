package controllers

import (
	"context"
	"net/http"
	"time"

	"whitelist/config"
	"whitelist/models"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

func CreateEntry(c *gin.Context) {
	var user models.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user.ID = primitive.NewObjectID()
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := config.WhitelistCollection.InsertOne(ctx, user)
	if err != nil {
		// Check if MongoDB rejected it because of the Unique Index constraint
		if mongo.IsDuplicateKeyError(err) {
			c.JSON(http.StatusConflict, gin.H{
				"error": "This MSISDN is already whitelisted in our system.",
			})
			return
		}

		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save record."})
		return
	}

	c.JSON(http.StatusCreated, user)
}

func GetAllEntries(c *gin.Context) {
	var users []models.User
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Filter: expiry_date MUST be greater than ($gt) the current time
	filter := bson.M{
		"expiry_date": bson.M{"$gt": time.Now()},
	}

	cursor, err := config.WhitelistCollection.Find(ctx, filter)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer cursor.Close(ctx)

	if err = cursor.All(ctx, &users); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	// If the array is empty, return an empty list instead of null
	if users == nil {
		users = []models.User{}
	}

	c.JSON(http.StatusOK, users)
}

func GetEntryByMSISDN(c *gin.Context) {
	msisdn := c.Param("msisdn")
	var user models.User

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := config.WhitelistCollection.FindOne(ctx, bson.M{"msisdn": msisdn}).Decode(&user)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "MSISDN record target not found"})
		return
	}

	c.JSON(http.StatusOK, user)
}

func UpdateEntryByMSISDN(c *gin.Context) {
	msisdn := c.Param("msisdn")
	var user models.User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	update := bson.M{
		"$set": bson.M{
			"full_name":   user.FullName,
			"msisdn":      user.MSISDN,
			"expiry_date": user.ExpiryDate,
			"updated_at":  time.Now(),
		},
	}

	result, err := config.WhitelistCollection.UpdateOne(ctx, bson.M{"msisdn": msisdn}, update)
	if err != nil || result.MatchedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Update failed; record not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Successfully updated entry"})
}

func DeleteEntryByMSISDN(c *gin.Context) {
	msisdn := c.Param("msisdn")

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := config.WhitelistCollection.DeleteOne(ctx, bson.M{"msisdn": msisdn})
	if err != nil || result.DeletedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Record target not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Successfully removed from whitelist"})
}
