package main

import (
	"context"
	"log"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// User represents the whitelisted entity in the network provider system
type User struct {
	ID         primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	FullName   string             `bson:"full_name" json:"full_name" binding:"required"`
	MSISDN     string             `bson:"msisdn" json:"msisdn" binding:"required"`
	ExpiryDate time.Time          `bson:"expiry_date" json:"expiry_date" binding:"required"`
	CreatedAt  time.Time          `bson:"created_at" json:"created_at"`
	UpdatedAt  time.Time          `bson:"updated_at" json:"updated_at"`
}

var collection *mongo.Collection

func init() {
	// Initialize MongoDB connection
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI("mongodb+srv://root:root@cluster0.zjv7fab.mongodb.net/"))
	if err != nil {
		log.Fatal("Failed to connect to MongoDB:", err)
	}

	collection = client.Database("telecom_db").Collection("whitelist")

	// Create a Unique Index on MSISDN to prevent duplicate numbers
	_, err = collection.Indexes().CreateOne(ctx, mongo.IndexModel{
		Keys:    bson.D{{Key: "msisdn", Value: 1}},
		Options: options.Index().SetUnique(true),
	})
	if err != nil {
		log.Println("Warning: Could not create unique index:", err)
	}
}

func main() {
	router := gin.Default()

	// Routes
	v1 := router.Group("/whitelist")
	{
		v1.POST("/", CreateEntry)
		v1.GET("/", GetAllEntries)
		v1.GET("/:id", GetEntryByID)
		v1.PUT("/:id", UpdateEntry)
		v1.DELETE("/:id", DeleteEntry)
	}

	router.Run(":8080")
}

// --- Handlers ---

func CreateEntry(c *gin.Context) {
	var user User
	if err := c.ShouldBindJSON(&user); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	user.ID = primitive.NewObjectID()
	user.CreatedAt = time.Now()
	user.UpdatedAt = time.Now()

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	_, err := collection.InsertOne(ctx, user)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to save record. Check for duplicate MSISDN."})
		return
	}

	c.JSON(http.StatusCreated, user)
}

func GetAllEntries(c *gin.Context) {
	var users []User
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	cursor, err := collection.Find(ctx, bson.M{})
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}
	defer cursor.Close(ctx)

	if err = cursor.All(ctx, &users); err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
		return
	}

	c.JSON(http.StatusOK, users)
}

func GetEntryByID(c *gin.Context) {
	id, _ := primitive.ObjectIDFromHex(c.Param("id"))
	var user User

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	err := collection.FindOne(ctx, bson.M{"_id": id}).Decode(&user)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "User not found"})
		return
	}

	c.JSON(http.StatusOK, user)
}

func UpdateEntry(c *gin.Context) {
	id, _ := primitive.ObjectIDFromHex(c.Param("id"))
	var user User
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

	result, err := collection.UpdateByID(ctx, id, update)
	if err != nil || result.MatchedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Update failed; record not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Successfully updated"})
}

func DeleteEntry(c *gin.Context) {
	id, _ := primitive.ObjectIDFromHex(c.Param("id"))

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	result, err := collection.DeleteOne(ctx, bson.M{"_id": id})
	if err != nil || result.DeletedCount == 0 {
		c.JSON(http.StatusNotFound, gin.H{"error": "Record not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"message": "Successfully removed from whitelist"})
}
