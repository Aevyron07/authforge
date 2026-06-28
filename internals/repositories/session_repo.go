package repositories

import (
	"context"
	"errors"
	"strconv"
	"time"

	"github.com/redis/go-redis/v9"
)

type SessionRepo struct {
	Redis *redis.Client
}


func NewSessionRepo(rdb *redis.Client) *SessionRepo {
	return &SessionRepo{
		Redis: rdb,
	}
}

func (r *SessionRepo) CreateSession( ctx context.Context,refreshToken string, userid int64) error{
	return r.Redis.Set( ctx, "session:"+refreshToken , userid , 7*24*time.Hour ).Err()
} 

func (r *SessionRepo) GetUserIDByRefreshToken(ctx context.Context,refreshToken string) (int64, error) {

	userIDStr, err := r.Redis.Get(
		ctx,
		"session:"+refreshToken,
	).Result()

	if err == redis.Nil {
		return 0, errors.New("session not found")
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
func (r *SessionRepo) DeleteSession(ctx context.Context,refreshToken string,) error  {
	return r.Redis.Del(ctx,"session:"+refreshToken,).Err()
}