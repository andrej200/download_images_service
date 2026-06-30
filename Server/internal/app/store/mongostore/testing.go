package mongostore

import (
	"context"
	"fmt"
	"testing"

	"go.mongodb.org/mongo-driver/mongo"
	"go.mongodb.org/mongo-driver/mongo/options"
)

// TestDb ...
func TestDb(t *testing.T, databaseURL string) (*mongo.Client, func(...string)) {
	t.Helper()

	ctx := context.TODO()

	client, err := mongo.Connect(ctx, options.Client().ApplyURI(databaseURL))
	if err != nil {
		t.Fatal(err)
	}

	err = client.Ping(ctx, nil)
	if err != nil {
		t.Fatal(err)
	}

	fmt.Println("Connected to MongoDB!")

	return client, func(tables ...string) {
		err := client.Disconnect(ctx)
		if err != nil {
			t.Fatal(err)
		}
		fmt.Println("Connection to MongoDB closed.")
	}

	// config := NewConfig()
	// config.DatabaseURL = databaseURL
	// s := New(config)
	// if err := s.Open(); err != nil {
	// 	t.Fatal(err)
	// }
	// return s, func(tables ...string) {
	// 	// if len(tables) > 0 {
	// 	// }
	// 	s.Close()
	// }
}
