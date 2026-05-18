package config

import (
	"context"
	"log"
	"time"

	"go.mongodb.org/mongo-driver/bson"
)

// StartExpiredCleaner runs a background loop to purge records expired for > 10 days
func StartExpiredCleaner() {
	// Run the routine inside a separate thread (Goroutine)
	go func() {
		// Check every 24 hours (Adjust to time.Minute during local testing if needed)
		ticker := time.NewTicker(24 * time.Hour)
		defer ticker.Stop()

		log.Println("Background scheduler initialized: Cleaning records expired > 10 days.")

		// Run an initial clean immediately on startup
		purgeExpiredRecords()

		for range ticker.C {
			purgeExpiredRecords()
		}
	}()
}

func purgeExpiredRecords() {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	defer cancel()

	// Calculate the threshold time (Current time minus 10 days)
	// Any record with an expiry_date older than this threshold gets deleted.
	threshold := time.Now().AddDate(0, 0, -10)

	filter := bson.M{
		"expiry_date": bson.M{"$lt": threshold},
	}

	result, err := WhitelistCollection.DeleteMany(ctx, filter)
	if err != nil {
		log.Printf("[Scheduler Error] Failed to purge historical expired entries: %v\n", err)
		return
	}

	if result.DeletedCount > 0 {
		log.Printf("[Scheduler Log] Successfully purged %d entries expired for more than 10 days.\n", result.DeletedCount)
	}
}
