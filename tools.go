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
		{"list_consumer_groups", "List consumer groups with their state, optionally filtered by topic", h.ListConsumerGroups},
		{"get_consumer_lag", "Get consumer lag (committed offset, end offset, lag) of a group per topic and partition", h.GetConsumerLag},
		{"read_messages", "Read messages of a topic partition from an offset without consumer group or offset commit", h.ReadMessages},
		{"search_messages", "Search messages by key and/or value content (contains / not contains) across partitions, bounded by time and result limits", h.SearchMessages},
		{"wait_for_message", "Wait until a message with the given key is published (to verify publication)", h.WaitForMessage},
		{"list_clusters", "List the cluster catalog (name, brokers, schema registry, CA, origin, verified). Use these names in the mandatory cluster parameter of the other tools", h.ListClusters},
		{"add_cluster", "Add a cluster (Kafka + Schema Registry pair) to the local catalog. Does not accept credentials", h.AddCluster},
		{"update_cluster", "Update brokers, schema registry or CA of a cluster; updating a company default creates an override", h.UpdateCluster},
		{"remove_cluster", "Remove a user cluster, or restore a company default overridden by the user. Company defaults cannot be deleted", h.RemoveCluster},
	}
	for _, t := range tools {
		if err := server.RegisterTool(t.name, t.description, t.handler); err != nil {
			return fmt.Errorf("error registering tool %s: %w", t.name, err)
		}
	}
	return nil
}

var _ toolRegistrar = (*mcp_golang.Server)(nil)
