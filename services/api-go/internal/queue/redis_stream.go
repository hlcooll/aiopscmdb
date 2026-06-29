package queue

import (
	"context"
	"errors"
	"time"

	"aiops-cmdb/services/api-go/internal/config"

	"github.com/redis/go-redis/v9"
)

const DiagnosisTaskStream = "aiops:diagnosis-tasks"

type RedisStream struct {
	client   *redis.Client
	stream   string
	group    string
	consumer string
}

func NewRedisStream(cfg config.RedisConfig) *RedisStream {
	return &RedisStream{
		client: redis.NewClient(&redis.Options{
			Addr:     cfg.Addr,
			Password: cfg.Password,
			DB:       cfg.DB,
		}),
		stream:   DiagnosisTaskStream,
		group:    "diagnosis-workers",
		consumer: "api-go-worker-1",
	}
}

func (q *RedisStream) Ping(ctx context.Context) error {
	if q == nil || q.client == nil {
		return errors.New("redis is not configured")
	}
	return q.client.Ping(ctx).Err()
}

func (q *RedisStream) EnsureGroup(ctx context.Context) error {
	if q == nil || q.client == nil {
		return errors.New("redis is not configured")
	}
	err := q.client.XGroupCreateMkStream(ctx, q.stream, q.group, "0").Err()
	if err != nil && err.Error() != "BUSYGROUP Consumer Group name already exists" {
		return err
	}
	return nil
}

func (q *RedisStream) EnqueueDiagnosisTask(ctx context.Context, taskID string) error {
	if q == nil || q.client == nil {
		return errors.New("redis is not configured")
	}
	return q.client.XAdd(ctx, &redis.XAddArgs{
		Stream: q.stream,
		Values: map[string]any{"task_id": taskID},
	}).Err()
}

func (q *RedisStream) ReadDiagnosisTasks(ctx context.Context) ([]redis.XMessage, error) {
	if q == nil || q.client == nil {
		return nil, errors.New("redis is not configured")
	}
	streams, err := q.client.XReadGroup(ctx, &redis.XReadGroupArgs{
		Group:    q.group,
		Consumer: q.consumer,
		Streams:  []string{q.stream, ">"},
		Count:    1,
		Block:    5 * time.Second,
	}).Result()
	if err != nil {
		if errors.Is(err, redis.Nil) {
			return nil, nil
		}
		return nil, err
	}
	if len(streams) == 0 {
		return nil, nil
	}
	return streams[0].Messages, nil
}

func (q *RedisStream) AckDiagnosisTask(ctx context.Context, messageID string) error {
	if q == nil || q.client == nil {
		return errors.New("redis is not configured")
	}
	return q.client.XAck(ctx, q.stream, q.group, messageID).Err()
}
