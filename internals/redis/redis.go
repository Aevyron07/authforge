package redis

import (
	"context"
	"os"

	"github.com/redis/go-redis/v9"
)
func Connect() (*redis.Client,error) {
	rdb:= redis.NewClient(
		&redis.Options{
			Addr: os.Getenv("REDIS_HOST") +":" +os.Getenv("REDIS_PORT"),
		},
	)
	err := rdb.Ping(
		context.Background(),
	).Err()

	if err!= nil {
		return nil,err
	}
	return rdb,nil
}