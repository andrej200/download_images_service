package model

import (
	validation "github.com/go-ozzo/ozzo-validation"
	"github.com/go-ozzo/ozzo-validation/is"
	"golang.org/x/crypto/bcrypt"
)

//User ...
type User struct {
	ID        string `bson:"_id,omitempty" json:"id"`
	Email     string `bson:"email" json:"email"`
	Org       string `bson:"org" json:"-"`
	Password2 string `bson:"password2" json:"password,omitempty"`
	Password  string `bson:"password" json:"-"`
	Address   string `bson:"address" json:"-"`
	Count     int    `bson:"count" json:"-"`
	Status    int    `bson:"status" json:"-"`
}

// Validate ...
func (u *User) Validate() error {
	return validation.ValidateStruct(u,
		validation.Field(&u.Email, validation.Required, is.Email),
		validation.Field(&u.Password2, validation.Required, validation.Length(6, 100)),
	)
}

// BeforeCreate ...
func (u *User) BeforeCreate() error {
	if len(u.Password2) > 0 {
		enc, err := encryptString(u.Password2)

		if err != nil {
			return err
		}

		u.Password = enc
	}

	return nil
}

// Sanitize ...
func (u *User) Sanitize() {
	u.Password2 = ""
}

// ComparePassword ...
func (u *User) ComparePassword(password string) bool {
	return bcrypt.CompareHashAndPassword([]byte(u.Password), []byte(password)) == nil
}

func encryptString(s string) (string, error) {
	b, err := bcrypt.GenerateFromPassword([]byte(s), bcrypt.MinCost)

	if err != nil {
		return "", err
	}

	return string(b), nil
}
