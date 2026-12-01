package kafka

import (
	"context"
	"fmt"
	"sort"
)

// GroupSummary resume un grupo de consumo.
type GroupSummary struct {
	Name  string
	State string
}

// PartitionLag es el atraso de un grupo en una partición.
type PartitionLag struct {
	Topic     string
	Partition int32
	Committed int64
	End       int64
	Lag       int64
}

// GroupLag es el resultado de consultar el lag de un grupo.
type GroupLag struct {
	Group string
	State string
	// NoOffsets indica que el grupo no tiene offsets confirmados para el alcance pedido.
	NoOffsets  bool
	Partitions []PartitionLag
	Total      int64
}

// ListConsumerGroups lista los grupos con su estado. Con topic no vacío solo
// devuelve los grupos que tienen offsets confirmados o asignación sobre ese topic.
func (c *Client) ListConsumerGroups(ctx context.Context, topic string) ([]GroupSummary, error) {
	ctx, cancel := c.opCtx(ctx)
	defer cancel()
	listed, err := c.admin.ListGroups(ctx)
	if err != nil {
		return nil, c.fail(err)
	}
	names := listed.Groups()
	var lags map[string]bool
	if topic != "" {
		all, err := c.admin.Lag(ctx, names...)
		if err != nil {
			return nil, c.fail(err)
		}
		lags = map[string]bool{}
		for g, l := range all {
			if _, ok := l.Lag[topic]; ok {
				lags[g] = true
			}
		}
	}
	out := make([]GroupSummary, 0, len(names))
	for _, n := range names {
		if topic != "" && !lags[n] {
			continue
		}
		out = append(out, GroupSummary{Name: n, State: listed[n].State})
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name < out[j].Name })
	return out, nil
}

// ConsumerLag calcula el lag de un grupo (offsets confirmados vs. offsets finales).
// Es de solo lectura: no confirma ni modifica offsets ni grupos.
func (c *Client) ConsumerLag(ctx context.Context, group, topic string) (*GroupLag, error) {
	ctx, cancel := c.opCtx(ctx)
	defer cancel()
	lags, err := c.admin.Lag(ctx, group)
	if err != nil {
		return nil, c.fail(err)
	}
	l, ok := lags[group]
	if !ok {
		return nil, fmt.Errorf("el grupo %q no existe", group)
	}
	if l.DescribeErr != nil {
		return nil, c.fail(l.DescribeErr)
	}
	if l.State == "Dead" {
		return nil, fmt.Errorf("el grupo %q no existe", group)
	}
	if l.FetchErr != nil {
		return nil, c.fail(l.FetchErr)
	}

	res := &GroupLag{Group: group, State: l.State}
	for t, parts := range l.Lag {
		if topic != "" && t != topic {
			continue
		}
		for p, m := range parts {
			if m.Err != nil || m.Commit.At < 0 {
				continue
			}
			res.Partitions = append(res.Partitions, PartitionLag{
				Topic: t, Partition: p, Committed: m.Commit.At, End: m.End.Offset, Lag: m.Lag,
			})
			res.Total += m.Lag
		}
	}
	sort.Slice(res.Partitions, func(i, j int) bool {
		a, b := res.Partitions[i], res.Partitions[j]
		if a.Topic != b.Topic {
			return a.Topic < b.Topic
		}
		return a.Partition < b.Partition
	})
	res.NoOffsets = len(res.Partitions) == 0
	return res, nil
}
