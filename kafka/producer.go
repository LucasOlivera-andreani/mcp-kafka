package kafka

import (
	"context"
	"fmt"
	"sort"

	"github.com/google/uuid"
	"github.com/twmb/franz-go/pkg/kgo"
)

// Produce sends a message to the Kafka topic.
// Código conservado: la tool está deshabilitada (solo lectura).
func (c *Client) Produce(ctx context.Context, topic string, key []byte, message []byte, headers map[string]any) (string, error) {
	if key == nil {
		key = []byte(uuid.New().String())
	}

	names := make([]string, 0, len(headers))
	for k := range headers {
		names = append(names, k)
	}
	sort.Strings(names)
	msgHeaders := make([]kgo.RecordHeader, 0, len(names))
	for _, k := range names {
		msgHeaders = append(msgHeaders, kgo.RecordHeader{Key: k, Value: fmt.Appendf(nil, "%v", headers[k])})
	}

	rec := &kgo.Record{Topic: topic, Key: key, Value: message, Headers: msgHeaders}
	ctx, cancel := c.opCtx(ctx)
	defer cancel()
	if err := c.kgo.ProduceSync(ctx, rec).FirstErr(); err != nil {
		return "", c.fail(err)
	}
	return fmt.Sprintf("message successfully produced to the Topic: %s, Partition: %d, Offset: %d", topic, rec.Partition, rec.Offset), nil
}
