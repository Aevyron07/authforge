package repositories

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type VerificationRepo struct {
	Redis *redis.Client
}

func NewVerificationRepo(rdb *redis.Client) *VerificationRepo {
	return &VerificationRepo{
		Redis: rdb,
	}
}


func (r *VerificationRepo) CreateVerificationToken(ctx context.Context,token string,userID int64) error {

	return r.Redis.Set(ctx,"verify:"+token,userID,24*time.Hour).Err()
}

func (r *VerificationRepo) GetUserIDByToken(ctx context.Context,token string) (int64, error) {

	userIDStr, err := r.Redis.Get(
		ctx,
		"verify:"+token,
	).Result()

	if err == redis.Nil {
		return 0, errors.New("verification token not found")
	}

	if err != nil {
		return 0, err
	}

	userID, err := strconv.ParseInt(userIDStr,10,64)

	if err != nil {
		return 0, err
	}

	return userID, nil
}

func (r *VerificationRepo) DeleteVerificationToken(ctx context.Context,token string) error {

	return r.Redis.Del(ctx,"verify:"+token).Err()
}