package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	kafka "github.com/kanapuli/mcp-kafka/kafka"
	mcp_golang "github.com/metoro-io/mcp-golang"
)

// ReadMessagesRequest es la entrada de read_messages.
type ReadMessagesRequest struct {
	Cluster string `json:"cluster" jsonschema:"required,description=Nombre del cluster del catálogo (ver list_clusters)"`
	Topic     string `json:"topic" jsonschema:"required,description=Topic a leer"`
	Partition int32  `json:"partition" jsonschema:"required,description=Partición a leer"`
	Offset    int64  `json:"offset" jsonschema:"required,description=Offset de inicio"`
	Limit     int    `json:"limit" jsonschema:"optional,description=Cantidad máxima de mensajes (default 10, máximo 1000)"`
}

// SearchMessagesRequest es la entrada de search_messages.
type SearchMessagesRequest struct {
	Cluster string `json:"cluster" jsonschema:"required,description=Nombre del cluster del catálogo (ver list_clusters)"`
	Topic       string  `json:"topic" jsonschema:"required,description=Topic donde buscar"`
	Key         *string `json:"key" jsonschema:"optional,description=Key exacta del mensaje"`
	Contains    string  `json:"contains" jsonschema:"optional,description=El value (texto o Avro como JSON) debe contener esta cadena (distingue mayúsculas)"`
	NotContains string  `json:"not_contains" jsonschema:"optional,description=El value no debe contener esta cadena (excluye mensajes nulos o no interpretables)"`
	Partitions  []int32 `json:"partitions" jsonschema:"optional,description=Particiones a recorrer (default todas)"`
	StartOffset *int64  `json:"start_offset" jsonschema:"optional,description=Offset desde el cual buscar en cada partición (default el inicio)"`
	MaxResults  int     `json:"max_results" jsonschema:"optional,description=Máximo de resultados (default 100, máximo 1000)"`
	TimeoutSecs int     `json:"timeout_seconds" jsonschema:"optional,description=Tiempo límite en segundos (limitado por --search-timeout)"`
}

// WaitForMessageRequest es la entrada de wait_for_message.
type WaitForMessageRequest struct {
	Cluster string `json:"cluster" jsonschema:"required,description=Nombre del cluster del catálogo (ver list_clusters)"`
	Topic       string `json:"topic" jsonschema:"required,description=Topic a observar"`
	Key         string `json:"key" jsonschema:"required,description=Key exacta que se espera"`
	TimeoutSecs int    `json:"timeout_seconds" jsonschema:"optional,description=Segundos a esperar (limitado por --wait-max-timeout)"`
	FromOffset  *int64 `json:"from_offset" jsonschema:"optional,description=Offset desde el cual mirar en cada partición (default: desde ahora)"`
	Since       string `json:"since" jsonschema:"optional,description=Timestamp RFC3339 desde el cual mirar (default: desde ahora)"`
}

func jsonResponse(v any) (*mcp_golang.ToolResponse, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, err
	}
	return mcp_golang.NewToolResponse(mcp_golang.NewTextContent(string(b))), nil
}

// ReadMessages lee mensajes por topic, partición y offset sin alterar offsets de grupos.
func (k *KafkaHandler) ReadMessages(ctx context.Context, req ReadMessagesRequest) (*mcp_golang.ToolResponse, error) {
	start := time.Now()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	limit := req.Limit
	if limit <= 0 {
		limit = 10
	}
	c, err := k.Pool.Get(ctx, req.Cluster)
	if err != nil {
		return nil, err
	}
	res, err := c.ReadMessages(ctx, req.Topic, req.Partition, req.Offset, limit)
	count := 0
	if res != nil {
		count = res.Count
	}
	k.logInvocation("read_messages", req.Cluster, req.Topic, start, err, "result_count", count)
	if err != nil {
		return nil, err
	}
	return jsonResponse(res)
}

// SearchMessages busca mensajes por key y/o contenido del value.
func (k *KafkaHandler) SearchMessages(ctx context.Context, req SearchMessagesRequest) (*mcp_golang.ToolResponse, error) {
	start := time.Now()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	c, err := k.Pool.Get(ctx, req.Cluster)
	if err != nil {
		return nil, err
	}
	res, err := c.SearchMessages(ctx, kafka.SearchParams{
		Topic: req.Topic, Key: req.Key, Contains: req.Contains, NotContains: req.NotContains,
		Partitions: req.Partitions, StartOffset: req.StartOffset, MaxResults: req.MaxResults,
		Timeout: time.Duration(req.TimeoutSecs) * time.Second,
	})
	count := 0
	if res != nil {
		count = res.Count
	}
	k.logInvocation("search_messages", req.Cluster, req.Topic, start, err, "result_count", count)
	if err != nil {
		return nil, err
	}
	return jsonResponse(res)
}

// WaitForMessage espera la publicación de un mensaje con la key indicada.
func (k *KafkaHandler) WaitForMessage(ctx context.Context, req WaitForMessageRequest) (*mcp_golang.ToolResponse, error) {
	start := time.Now()
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	var since *time.Time
	if req.Since != "" {
		t, err := time.Parse(time.RFC3339, req.Since)
		if err != nil {
			return nil, fmt.Errorf("since debe ser RFC3339: %w", err)
		}
		since = &t
	}
	c, err := k.Pool.Get(ctx, req.Cluster)
	if err != nil {
		return nil, err
	}
	res, err := c.WaitForMessage(ctx, req.Topic, req.Key, time.Duration(req.TimeoutSecs)*time.Second, req.FromOffset, since)
	found := false
	if res != nil {
		found = res.Found
	}
	k.logInvocation("wait_for_message", req.Cluster, req.Topic, start, err, "found", found)
	if err != nil {
		return nil, err
	}
	return jsonResponse(res)
}
