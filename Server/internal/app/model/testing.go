package model

import "testing"

// TestUser ...
func TestUser(t *testing.T) *User {
	return &User{
		Email:     "user@example.org",
		Org:       "ООО Тест2",
		Password2: "12345678",
		Address:   "Улица",
		Count:     100,
		Status:    0,
	}
}
