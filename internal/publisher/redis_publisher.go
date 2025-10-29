package publisher

import (
	"fmt"

	"context"
	"github.com/hibiken/asynq"
)

type redisTaskPublisher struct {
	client *asynq.Client
}

func NewRedisTaskPublisher(redisAddr string) (TaskPublisher, error) {
	client := asynq.NewClient(asynq.RedisClientOpt{Addr: redisAddr})
	if err := client.Ping(); err != nil {
		return nil, fmt.Errorf("não foi possível conectar ao Redis: %w", err)
	}

	return &redisTaskPublisher{client: client}, nil
}

func (r *redisTaskPublisher) Publish(ctx context.Context, taskType string, payload []byte) error {
	task := asynq.NewTask(taskType, payload)
	_, err := r.client.EnqueueContext(ctx, task)
	return err
}

func (r *redisTaskPublisher) Close() error {
	return r.client.Close()
}