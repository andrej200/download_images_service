package store

import (
	"github.com/andrej200/GoProject/internal/app/model"
)

// UserRepository ...
type UserRepository interface {
	Create(*model.User) error
	Find(string) (*model.User, error)
	FindByEmail(string) (*model.User, error)
}
