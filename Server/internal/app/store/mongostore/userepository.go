package mongostore

import (
	"fmt"

	"github.com/andrej200/GoProject/internal/app/model"
	"github.com/andrej200/GoProject/internal/app/store"
	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/bson/primitive"
	"go.mongodb.org/mongo-driver/mongo"
)

//UserRepository ...
type UserRepository struct {
	store      *Store
	collection *mongo.Collection
}

// Create ...
func (r *UserRepository) Create(u *model.User) error {
	if err := u.Validate(); err != nil {
		return err
	}

	if err := u.BeforeCreate(); err != nil {
		return err
	}

	// fmt.Println("Create1")
	insertResult, err := r.collection.InsertOne(r.store.ctx, u)
	if err != nil {
		return err
	}

	// id := ""

	if oid, ok := insertResult.InsertedID.(primitive.ObjectID); ok {
		// return c.JSON(http.StatusCreated, map[string]interface{}{
		// 	"id": oid.Hex(),
		// })
		u.ID = oid.Hex()
	}

	fmt.Println("Inserted a single document: ", u.ID)
	return nil
}

// FindByEmail ...
func (r *UserRepository) FindByEmail(email string) (*model.User, error) {

	filter := bson.D{primitive.E{Key: "email", Value: email}}

	e := &model.User{}

	err := r.collection.FindOne(r.store.ctx, filter).Decode(e)

	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, store.ErrRecordNotFound
		}
		return nil, err
	}

	return e, nil
}

// Find ...
func (r *UserRepository) Find(id string) (*model.User, error) {

	objectId, err := primitive.ObjectIDFromHex(id)
	if err != nil {
		return nil, store.ErrRecordNotFound
	}

	filter := bson.M{"_id": objectId}

	e := &model.User{}

	err = r.collection.FindOne(r.store.ctx, filter).Decode(e)
	if err != nil {
		if err == mongo.ErrNoDocuments {
			return nil, store.ErrRecordNotFound
		}
		return nil, err
	}

	return e, nil
}
