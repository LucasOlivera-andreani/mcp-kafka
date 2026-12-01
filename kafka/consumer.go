package kafka

import (
	"context"
	"fmt"
	"time"

	"github.com/twmb/franz-go/pkg/kgo"
)

// SimpleConsume consume mensajes con un grupo persistente y auto-commit.
// Código conservado: la tool está deshabilitada (solo lectura); esta función
// modifica offsets de grupo y por eso no se expone.
func (c *Client) SimpleConsume(ctx context.Context, topics []string, timeout time.Duration) ([]string, error) {
	cl, err := c.newReader(
		kgo.ConsumerGroup(c.consumerGroupID),
		kgo.ConsumeTopics(topics...),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()),
	)
	if err != nil {
		return nil, c.fail(err)
	}
	defer cl.Close()

	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var messages []string
	for {
		fetches := cl.PollFetches(ctx)
		if ctx.Err() != nil {
			return messages, nil
		}
		if errs := fetches.Errors(); len(errs) > 0 {
			return messages, c.fail(errs[0].Err)
		}
		fetches.EachRecord(func(r *kgo.Record) {
			messages = append(messages, fmt.Sprintf("Message received: topic=%s, partition=%d, offset=%d, key=%s, value=%s",
				r.Topic, r.Partition, r.Offset, string(r.Key), string(r.Value)))
		})
	}
}
