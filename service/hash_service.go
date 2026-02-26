package service

import (
	"context"
	"crypto/sha256"
	"fmt"
	"time"

	"hash-generation/db"
	"hash-generation/models"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/mongo"
)

const (
	base62Chars = "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789"
	hashLength  = 10
)

// GenerateHash returns the same hash for the same input every time.
// If the input was seen before, the stored record is returned directly.
func GenerateHash(input string) (*models.HashRecord, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	// Return existing record if this input was already hashed.
	var existing models.HashRecord
	err := db.HashCollection.FindOne(ctx, bson.M{"input": input}).Decode(&existing)
	if err == nil {
		return &existing, nil
	}
	if err != mongo.ErrNoDocuments {
		return nil, fmt.Errorf("failed to look up input: %w", err)
	}

	// First time seeing this input — generate and store.
	record := &models.HashRecord{
		Input:     input,
		Hash:      generateHash(input),
		CreatedAt: time.Now().UTC(),
	}

	insertCtx, insertCancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer insertCancel()

	_, insertErr := db.HashCollection.InsertOne(insertCtx, record)
	if insertErr == nil {
		return record, nil
	}

	// Race condition: another request inserted the same input concurrently.
	if mongo.IsDuplicateKeyError(insertErr) {
		lookupCtx, lookupCancel := context.WithTimeout(context.Background(), 5*time.Second)
		defer lookupCancel()
		if err := db.HashCollection.FindOne(lookupCtx, bson.M{"input": input}).Decode(&existing); err != nil {
			return nil, fmt.Errorf("failed to retrieve hash after concurrent insert: %w", err)
		}
		return &existing, nil
	}

	return nil, fmt.Errorf("failed to store hash: %w", insertErr)
}

// GetByHash looks up a hash record by its hash value.
func GetByHash(hash string) (*models.HashRecord, error) {
	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()

	var record models.HashRecord
	err := db.HashCollection.FindOne(ctx, bson.M{"hash": hash}).Decode(&record)
	if err != nil {
		return nil, err
	}
	return &record, nil
}

// generateHash deterministically maps input → 10-char base62 string via SHA-256.
func generateHash(input string) string {
	sum := sha256.Sum256([]byte(input))
	return toBase62(sum[:], hashLength)
}

// toBase62 converts bytes to a base62 string of the requested length.
func toBase62(data []byte, length int) string {
	result := make([]byte, length)
	for i := 0; i < length; i++ {
		result[i] = base62Chars[int(data[i])%len(base62Chars)]
	}
	return string(result)
}
