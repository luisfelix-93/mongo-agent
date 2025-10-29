package publisher

import "context"

type TaskPublisher interface {
	Publish(ctx context.Context, taskType string, payload []byte) error
	Close() error
}

const (
	TaskTypeProcessMetric = "metrics:process"
)

