package queue

import (
	"context"
	"encoding/json"
	"errors"
	"time"

	"github.com/Guilhermee-ds/BrokerGo/internal/models"
	"github.com/redis/go-redis/v9"
)

type RedisQueue struct {
	Client *redis.Client
	Ctx    context.Context
}

func NewRedisQueue(addr string) *RedisQueue {
	rdb := redis.NewClient(&redis.Options{Addr: addr})
	return &RedisQueue{Client: rdb, Ctx: context.Background()}
}

func (rq *RedisQueue) Enqueue(queue string, job models.Job) error {
	b, err := json.Marshal(job)
	if err != nil {
		return err
	}

	return rq.Client.LPush(rq.Ctx, queue, b).Err()
}

func (rq *RedisQueue) BRPop(timeout time.Duration, queues ...string) (string, []byte, error) {
	res, err := rq.Client.BRPop(rq.Ctx, timeout, queues...).Result()
	if err != nil {
		return "", nil, err
	}

	if len(res) < 2 {
		return "", nil, errors.New("unexpected BRPOP resut")
	}
	return res[0], []byte(res[1]), nil
}

func (rq *RedisQueue) LLen(queue string) (int64, error) {
	return rq.Client.LLen(rq.Ctx, queue).Result()
}
