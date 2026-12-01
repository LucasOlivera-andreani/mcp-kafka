package kafka

import (
	"context"
	"fmt"
	"sort"
)

// TopicSummary resume un topic para el listado.
type TopicSummary struct {
	Name              string
	NumPartitions     int
	ReplicationFactor int
}

// PartitionInfo describe una partición de un topic.
type PartitionInfo struct {
	ID              int32
	Leader          int32
	LeaderEpoch     int32
	Replicas        []int32
	Isr             []int32
	OfflineReplicas []int32
	Err             error
}

// TopicInfo describe un topic.
type TopicInfo struct {
	Name       string
	IsInternal bool
	Partitions []PartitionInfo
}

// CreateTopic creates a new topic with the given name, number of partitions, and replication factor.
// Código conservado: la tool está deshabilitada (solo lectura).
func (c *Client) CreateTopic(ctx context.Context, topic string, numPartitions int32, replicationFactor int16) error {
	ctx, cancel := c.opCtx(ctx)
	defer cancel()
	resp, err := c.admin.CreateTopic(ctx, numPartitions, replicationFactor, nil, topic)
	if err != nil {
		return c.fail(err)
	}
	return resp.Err
}

// DeleteTopic deletes the specified topic.
// Código conservado: la tool está deshabilitada (solo lectura).
func (c *Client) DeleteTopic(ctx context.Context, topic string) error {
	ctx, cancel := c.opCtx(ctx)
	defer cancel()
	resps, err := c.admin.DeleteTopics(ctx, topic)
	if err != nil {
		return c.fail(err)
	}
	for _, r := range resps {
		if r.Err != nil {
			return r.Err
		}
	}
	return nil
}

// ListTopics lists all topics ordered by name.
func (c *Client) ListTopics(ctx context.Context) ([]TopicSummary, error) {
	ctx, cancel := c.opCtx(ctx)
	defer cancel()
	details, err := c.admin.ListTopics(ctx)
	if err != nil {
		return nil, c.fail(err)
	}
	out := make([]TopicSummary, 0, len(details))
	for name, d := range details {
		out = append(out, TopicSummary{
			Name:              name,
			NumPartitions:     len(d.Partitions),
			ReplicationFactor: d.Partitions.NumReplicas(),
		})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// DescribeTopic describes the specified topic.
func (c *Client) DescribeTopic(ctx context.Context, topic string) (*TopicInfo, error) {
	ctx, cancel := c.opCtx(ctx)
	defer cancel()
	details, err := c.admin.ListTopics(ctx, topic)
	if err != nil {
		return nil, c.fail(err)
	}
	d, ok := details[topic]
	if !ok || d.Err != nil {
		return nil, fmt.Errorf("el topic %q no existe", topic)
	}
	info := &TopicInfo{Name: d.Topic, IsInternal: d.IsInternal}
	for _, p := range d.Partitions.Sorted() {
		info.Partitions = append(info.Partitions, PartitionInfo{
			ID:              p.Partition,
			Leader:          p.Leader,
			LeaderEpoch:     p.LeaderEpoch,
			Replicas:        p.Replicas,
			Isr:             p.ISR,
			OfflineReplicas: p.OfflineReplicas,
			Err:             p.Err,
		})
	}
	return info, nil
}
