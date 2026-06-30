package mongostore

import (
	"context"

	"github.com/andrej200/GoProject/internal/app/store"
	"go.mongodb.org/mongo-driver/mongo"
)

//Store ...
type Store struct {
	// config         *Config
	client         *mongo.Client
	userRepository *UserRepository
	ctx            context.Context
}

// New ...
func New(client *mongo.Client) *Store {
	return &Store{
		client: client,
	}
}

//User ...
func (s *Store) User() store.UserRepository {
	if s.userRepository != nil {
		return s.userRepository
	}

	s.userRepository = &UserRepository{
		store:      s,
		collection: s.client.Database("app").Collection("users"),
	}

	return s.userRepository
}

// // Open ...
// func (s *Store) Open() error {
// 	s.ctx = context.TODO()
// 	client, err := mongo.Connect(s.ctx, options.Client().ApplyURI(s.config.DatabaseURL))
// 	if err != nil {
// 		return err
// 	}
// 	err = client.Ping(s.ctx, nil)
// 	if err != nil {
// 		return err
// 	}
// 	fmt.Println("Connected to MongoDB!")
// 	s.client = client
// 	// s.db = db
// 	return nil
// }
// // Close ...
// func (s *Store) Close() {
// 	err := s.client.Disconnect(s.ctx)
// 	if err != nil {
// 		log.Fatal(err)
// 	}
// 	fmt.Println("Connection to MongoDB closed.")
// }
