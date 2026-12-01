package main

import (
	"context"
	"fmt"
	"strings"
	"time"

	"github.com/kanapuli/mcp-kafka/catalog"
	kafka "github.com/kanapuli/mcp-kafka/kafka"
	mcp_golang "github.com/metoro-io/mcp-golang"
	"go.uber.org/zap"
)

// KafkaHandler is a struct that handles Kafka operations for the mcp-kafka tool
type KafkaHandler struct {
	Pool     *ClientPool
	Registry *catalog.Registry
	Logger   *zap.SugaredLogger
}

// logInvocation registra la ejecución de una tool (tool.invoked).
func (k *KafkaHandler) logInvocation(tool, cluster, topic string, start time.Time, err error, extra ...any) {
	fields := append([]any{"tool", tool, "cluster", cluster, "topic", topic, "duration_ms", time.Since(start).Milliseconds()}, extra...)
	if err != nil {
		fields = append(fields, "error", err.Error())
	}
	k.Logger.Infow("tool.invoked", fields...)
}

// CreateTopic creates a new Kafka topic. Deshabilitada: no se registra (solo lectura).
func (k *KafkaHandler) CreateTopic(ctx context.Context, req Request) (*mcp_golang.ToolResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c, err := k.Pool.Get(ctx, req.Cluster)
	if err != nil {
		return nil, err
	}
	if err := c.CreateTopic(ctx, req.Topic, req.NumPartitions, req.ReplicationFactor); err != nil {
		return nil, err
	}
	return mcp_golang.NewToolResponse(mcp_golang.NewTextContent(fmt.Sprintf("Topic %s is created", req.Topic))), nil
}

// DeleteTopic deletes an existing Kafka topic. Deshabilitada: no se registra (solo lectura).
func (k *KafkaHandler) DeleteTopic(ctx context.Context, req Request) (*mcp_golang.ToolResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c, err := k.Pool.Get(ctx, req.Cluster)
	if err != nil {
		return nil, err
	}
	if err := c.DeleteTopic(ctx, req.Topic); err != nil {
		return nil, err
	}
	return mcp_golang.NewToolResponse(mcp_golang.NewTextContent(fmt.Sprintf("Topic %s is deleted", req.Topic))), nil
}

// ListTopics lists all existing Kafka topics
func (k *KafkaHandler) ListTopics(ctx context.Context, req Request) (*mcp_golang.ToolResponse, error) {
	start := time.Now()
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	c, err := k.Pool.Get(ctx, req.Cluster)
	if err != nil {
		return nil, err
	}
	topics, err := c.ListTopics(ctx)
	k.logInvocation("list_topics", req.Cluster, "", start, err, "result_count", len(topics))
	if err != nil {
		return nil, err
	}

	return mcp_golang.NewToolResponse(mcp_golang.NewTextContent(formatTopicList(req.Submitter, topics))), nil
}

func formatTopicList(submitter string, topics []kafka.TopicSummary) string {
	response := fmt.Sprintf("Hey %s, Format the following details in a nice table format or in a json format\n", submitter)
	response += "Available Topics\n"
	for i, t := range topics {
		response += fmt.Sprintf("%d - Name: %s, Replication Factor: %d, Partitions: %d\n", i+1, t.Name, t.ReplicationFactor, t.NumPartitions)
	}
	return response
}

// DescribeTopic describes the specified topic
func (k *KafkaHandler) DescribeTopic(ctx context.Context, req Request) (*mcp_golang.ToolResponse, error) {
	start := time.Now()
	if err := ctx.Err(); err != nil {
		return nil, err
	}

	c, err := k.Pool.Get(ctx, req.Cluster)
	if err != nil {
		return nil, err
	}
	info, err := c.DescribeTopic(ctx, req.Topic)
	k.logInvocation("describe_topic", req.Cluster, req.Topic, start, err)
	if err != nil {
		return nil, err
	}

	var b strings.Builder
	fmt.Fprintf(&b, "Hey %s, Format the following details in a nice table format or in a json format\n", req.Submitter)
	fmt.Fprintf(&b, "Topic Name: %s\n", info.Name)
	if info.IsInternal {
		b.WriteString("Topic is an internal\n")
	} else {
		b.WriteString("Topic is not internal\n")
	}
	b.WriteString("## Topic Partition Details\n")
	for i, p := range info.Partitions {
		fmt.Fprintf(&b, "%d) Partition ID: %d\n", i+1, p.ID)
		fmt.Fprintf(&b, "Partition Leader Broker ID: %d\n", p.Leader)
		fmt.Fprintf(&b, "Partition Leader Epoch: %d\n", p.LeaderEpoch)
		fmt.Fprintf(&b, "Partition Replicas: %v\n", p.Replicas)
		fmt.Fprintf(&b, "Partition Errors: %v\n", p.Err)
		fmt.Fprintf(&b, "Insync replicas: %v\n", p.Isr)
		fmt.Fprintf(&b, "Offline Replicas: %v\n", p.OfflineReplicas)
	}

	return mcp_golang.NewToolResponse(mcp_golang.NewTextContent(b.String())), nil
}

// Produce sends a message to the Kafka topic. Deshabilitada: no se registra (solo lectura).
func (k *KafkaHandler) Produce(ctx context.Context, req Request) (*mcp_golang.ToolResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c, err := k.Pool.Get(ctx, req.Cluster)
	if err != nil {
		return nil, err
	}
	response, err := c.Produce(ctx, req.Topic, []byte(req.ProduceMessageKey), []byte(req.ProduceMessageValue), req.ProduceMessageHeaders)
	if err != nil {
		return nil, err
	}
	return mcp_golang.NewToolResponse(mcp_golang.NewTextContent(response)), nil
}

// Consume consume con grupo persistente y commit. Deshabilitada: no se registra (solo lectura).
func (k *KafkaHandler) Consume(ctx context.Context, req Request) (*mcp_golang.ToolResponse, error) {
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c, err := k.Pool.Get(ctx, req.Cluster)
	if err != nil {
		return nil, err
	}
	response, err := c.SimpleConsume(ctx, []string{req.Topic}, time.Duration(req.ConsumerTimeout)*time.Second)
	if err != nil {
		return nil, err
	}

	consumedMessages := fmt.Sprintf("Hey %s, Here are the consumed messages for the topic: %v. Format it in a very presentable way\n", req.Submitter, req.Topic)
	for i, msg := range response {
		consumedMessages += fmt.Sprintf("%d. %s\n", i, msg)
	}
	return mcp_golang.NewToolResponse(mcp_golang.NewTextContent(consumedMessages)), nil
}
