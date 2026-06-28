package repositories

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type ResetPasswordRepo struct {
	Redis *redis.Client
}

func NewResetPasswordRepo(rdb *redis.Client) *ResetPasswordRepo {
	return &ResetPasswordRepo{
		Redis: rdb,
	}
}


func (r *ResetPasswordRepo) CreateResetToken(ctx context.Context,token string,userID int64,) error {

	return r.Redis.Set(ctx,"reset:"+token,userID,30*time.Minute).Err()
}

func (r *ResetPasswordRepo) GetUserIDByToken(ctx context.Context,token string,) (int64, error) {

	userIDStr, err := r.Redis.Get(ctx,"reset:"+token).Result()

	if err == redis.Nil {
		return 0, errors.New("reset token not found")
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

func (r *ResetPasswordRepo) DeleteResetToken(ctx context.Context,token string) error {

	return r.Redis.Del(ctx,"reset:"+token,).Err()
}