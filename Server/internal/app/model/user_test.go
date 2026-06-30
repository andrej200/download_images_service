package model_test

import (
	"testing"

	"github.com/andrej200/GoProject/internal/app/model"
	"github.com/stretchr/testify/assert"
)

func TestUser_Validation(t *testing.T) {
	testCases := []struct {
		name     string
		u        func() *model.User
		isValide bool
	}{
		{
			name:     "valid",
			u:        func() *model.User { return model.TestUser(t) },
			isValide: true,
		},
		{
			name: "empty email",
			u: func() *model.User {
				u := model.TestUser(t)
				u.Email = ""
				return u
			},
			isValide: false,
		},
		{
			name: "invalid email",
			u: func() *model.User {
				u := model.TestUser(t)
				u.Email = "invalid"
				return u
			},
			isValide: false,
		},
		{
			name: "empty password",
			u: func() *model.User {
				u := model.TestUser(t)
				u.Password2 = ""
				return u
			},
			isValide: false,
		},
		{
			name: "short password",
			u: func() *model.User {
				u := model.TestUser(t)
				u.Password2 = "short"
				return u
			},
			isValide: false,
		},
	}

	for _, tc := range testCases {
		t.Run(tc.name, func(t *testing.T) {
			if tc.isValide {
				assert.NoError(t, tc.u().Validate())
			} else {
				assert.Error(t, tc.u().Validate())
			}
		})
	}
}

func TestUser_BeforeCreate(t *testing.T) {
	u := model.TestUser(t)

	assert.NoError(t, u.BeforeCreate())
	assert.NotEmpty(t, u.Password)
}
