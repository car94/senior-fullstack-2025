package repository

import (
	"encoding/json"
	"fmt"

	"go-fiber-login-redis/internal/config"
	"go-fiber-login-redis/internal/models"
)

func GetUserByUsername(username string) (*models.User, error) {
	key := fmt.Sprintf("Login:", username)

	data, err := config.RDB.Get(config.Ctx, key).Result()
	if err != nil {
		return nil, err
	}

	var user models.User
	if err := json.Unmarshal([]byte(data), &user); err != nil {
		return nil, err
	}

	return &user, nil
}