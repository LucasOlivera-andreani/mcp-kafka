package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	mcp_golang "github.com/metoro-io/mcp-golang"
)

// ListGroupsRequest es la entrada de list_consumer_groups.
type ListGroupsRequest struct {
	Cluster string `json:"cluster" jsonschema:"required,description=Nombre del cluster del catálogo (ver list_clusters)"`
	Topic string `json:"topic" jsonschema:"optional,description=Si se indica, solo lista los grupos que consumen este topic"`
}

// LagRequest es la entrada de get_consumer_lag.
type LagRequest struct {
	Cluster string `json:"cluster" jsonschema:"required,description=Nombre del cluster del catálogo (ver list_clusters)"`
	Group string `json:"group" jsonschema:"required,description=Nombre del grupo de consumo"`
	Topic string `json:"topic" jsonschema:"optional,description=Si se indica, limita el lag a este topic"`
}

// ListConsumerGroups lista los grupos de consumo con su estado.
func (k *KafkaHandler) ListConsumerGroups(ctx context.Context, req ListGroupsRequest) (*mcp_golang.ToolResponse, error) {
	start := time.Now()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c, err := k.Pool.Get(ctx, req.Cluster)
	if err != nil {
		return nil, err
	}
	groups, err := c.ListConsumerGroups(ctx, req.Topic)
	k.logInvocation("list_consumer_groups", req.Cluster, req.Topic, start, err, "result_count", len(groups))
	if err != nil {
		return nil, err
	}
	var b strings.Builder
	b.WriteString("Consumer groups\n")
	for i, g := range groups {
		fmt.Fprintf(&b, "%d - Group: %s, State: %s\n", i+1, g.Name, g.State)
	}
	if len(groups) == 0 {
		b.WriteString("(sin grupos)\n")
	}
	return mcp_golang.NewToolResponse(mcp_golang.NewTextContent(b.String())), nil
}

// GetConsumerLag informa el lag de un grupo por topic y partición.
func (k *KafkaHandler) GetConsumerLag(ctx context.Context, req LagRequest) (*mcp_golang.ToolResponse, error) {
	start := time.Now()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c, err := k.Pool.Get(ctx, req.Cluster)
	if err != nil {
		return nil, err
	}
	lag, err := c.ConsumerLag(ctx, req.Group, req.Topic)
	k.logInvocation("get_consumer_lag", req.Cluster, req.Topic, start, err, "group", req.Group)
	if err != nil {
		return nil, err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Group: %s, State: %s\n", lag.Group, lag.State)
	if lag.NoOffsets {
		b.WriteString("sin offsets confirmados\n")
		return mcp_golang.NewToolResponse(mcp_golang.NewTextContent(b.String())), nil
	}
	for _, p := range lag.Partitions {
		fmt.Fprintf(&b, "Topic: %s, Partition: %d, Committed: %d, End: %d, Lag: %d\n", p.Topic, p.Partition, p.Committed, p.End, p.Lag)
	}
	fmt.Fprintf(&b, "Total lag: %d\n", lag.Total)
	return mcp_golang.NewToolResponse(mcp_golang.NewTextContent(b.String())), nil
}
