package main

import (
	"fmt"

	mcp_golang "github.com/metoro-io/mcp-golang"
)

// toolRegistrar es la parte del servidor MCP que registra tools.
type toolRegistrar interface {
	RegisterTool(name string, description string, handler any) error
}

// registerTools registra las tools de solo lectura. Las tools de escritura
// (create_topic, delete_topic, produce_message) y consume_messages permanecen
// implementadas en KafkaHandler pero no se registran.
func registerTools(server toolRegistrar, h *KafkaHandler) error {
	tools := []struct {
		name, description string
		handler           any
	}{
		{"list_topics", "List all available topics", h.ListTopics},
		{"describe_topic", "Describe a kafka topic", h.DescribeTopic},
	}
	for _, t := range tools {
		if err := server.RegisterTool(t.name, t.description, t.handler); err != nil {
			return fmt.Errorf("error registering tool %s: %w", t.name, err)
		}
	}
	return nil
}

var _ toolRegistrar = (*mcp_golang.Server)(nil)
