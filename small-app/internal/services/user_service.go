package services

import "small-app/internal/models"

func FetchUsers() []models.User {
	return []models.User{
		{
			ID:   1,
			Name: "Alice",
		},
		{
			ID:   2,
			Name: "Bob",
		},
	}
}
