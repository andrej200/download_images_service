package mongostore_test

import (
	"testing"

	"github.com/andrej200/GoProject/internal/app/model"
	"github.com/andrej200/GoProject/internal/app/store"
	"github.com/andrej200/GoProject/internal/app/store/mongostore"
	"github.com/stretchr/testify/assert"
)

func TestUserRepository_Create(t *testing.T) {
	cli, teardown := mongostore.TestDb(t, databaseURL)
	defer teardown("user")
	// fmt.Println("Test Create")
	s := mongostore.New(cli)
	// u, err := s.User().Create(&model.User{
	// 	Email:     "user@example.org",
	// 	Org:       "ООО Тест",
	// 	Password2: "1234",
	// 	Password:  "1234",
	// 	Address:   "Улица",
	// 	Count:     100,
	// 	Status:    0,
	// })
	u := model.TestUser(t)
	err := s.User().Create(u)
	// fmt.Println("Test Create2")
	assert.NoError(t, err)
	assert.NotNil(t, u)
	assert.NotEqual(t, u, "")
}

func TestUserRepository_FindByEmail(t *testing.T) {
	cli, teardown := mongostore.TestDb(t, databaseURL)
	defer teardown("user")

	email := "user2@example.org"
	s := mongostore.New(cli)

	_, err := s.User().FindByEmail(email)
	assert.EqualError(t, err, store.ErrRecordNotFound.Error())

	u := model.TestUser(t)
	u.Email = email
	// s.User().Create(&model.User{
	// 	Email:     "user2@example.org",
	// 	Org:       "ООО Тест2",
	// 	Password2: "1234",
	// 	Password:  "1234",
	// 	Address:   "Улица",
	// 	Count:     100,
	// 	Status:    0,
	// })
	s.User().Create(u)

	u, err = s.User().FindByEmail(email)

	assert.NoError(t, err)
	assert.NotNil(t, u)
}

func TestUserRepository_Find(t *testing.T) {
	cli, teardown := mongostore.TestDb(t, databaseURL)
	defer teardown("user")

	// email := "user2@example.org"
	s := mongostore.New(cli)
	u1 := model.TestUser(t)
	s.User().Create(u1)
	u2, err := s.User().Find(u1.ID)

	assert.NoError(t, err)
	assert.NotNil(t, u2)
}
