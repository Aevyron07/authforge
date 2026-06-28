package repositories

import (
	"context"
	"time"

	"github.com/redis/go-redis/v9"
)

type RateLimitRepo struct {
	Redis *redis.Client
}

func NewRateLimitRepo(rdb *redis.Client) *RateLimitRepo{
	return &RateLimitRepo{
		Redis: rdb,
	}
}
const (
	LoginAttemptTTL = 15 * time.Minute
)
func (r *RateLimitRepo) IncrementEmailAttempts(ctx context.Context, email string) error {
	key:= "login_attempts_email:"+email

	count,err:= r.Redis.Incr(ctx,key).Result()
	if err!= nil {
		return  err
	}

	if count == 1 {
		r.Redis.Expire(ctx,key,LoginAttemptTTL)
	}

	return nil

}	

func (r *RateLimitRepo) IncrementIPAttempts(ctx context.Context,ip string) error {

	key := "login_attempts_ip:" + ip

	count, err := r.Redis.Incr(ctx,key,).Result()

	if err != nil {
		return err
	}

	if count == 1 {
		r.Redis.Expire(ctx,key,LoginAttemptTTL)
	}

	return nil
}

func (r *RateLimitRepo) GetEmailAttempts(ctx context.Context,email string) (int64, error) {

	key := "login_attempts_email:" + email

	count, err := r.Redis.Get(
		ctx,
		key,
	).Int64()

	if err == redis.Nil {
		return 0, nil
	}

	return count, err
}

func (r *RateLimitRepo) GetIPAttempts(ctx context.Context,ip string) (int64, error) {

	key := "login_attempts_ip:" + ip

	count, err := r.Redis.Get(
		ctx,
		key,
	).Int64()

	if err == redis.Nil {
		return 0, nil
	}

	return count, err
}

func (r *RateLimitRepo) ResetEmailAttempts(ctx context.Context,email string) error {

	return r.Redis.Del(
		ctx,
		"login_attempts_email:"+email,
	).Err()
}

func (r *RateLimitRepo) ResetIPAttempts(ctx context.Context,ip string) error {

	return r.Redis.Del(
		ctx,
		"login_attempts_ip:"+ip,
	).Err()
}	