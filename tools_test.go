package main

import (
	"strings"
	"testing"

	"github.com/kanapuli/mcp-kafka/kafka"
)

func TestFormatTopicListNumbering(t *testing.T) {
	three := formatTopicList("qa", []kafka.TopicSummary{{Name: "a"}, {Name: "b"}, {Name: "c"}})
	for _, want := range []string{"1 - Name: a", "2 - Name: b", "3 - Name: c"} {
		if !strings.Contains(three, want) {
			t.Errorf("falta %q en %q", want, three)
		}
	}
	one := formatTopicList("qa", []kafka.TopicSummary{{Name: "solo"}})
	if !strings.Contains(one, "1 - Name: solo") || strings.Contains(one, "2 - ") {
		t.Errorf("numeración inesperada: %q", one)
	}
}

type fakeRegistrar struct{ names []string }

func (f *fakeRegistrar) RegisterTool(name, _ string, _ any) error {
	f.names = append(f.names, name)
	return nil
}

func TestRegisterToolsReadOnly(t *testing.T) {
	f := &fakeRegistrar{}
	if err := registerTools(f, &KafkaHandler{}); err != nil {
		t.Fatal(err)
	}
	got := map[string]bool{}
	for _, n := range f.names {
		got[n] = true
	}
	for _, banned := range []string{"create_topic", "delete_topic", "produce_message", "consume_messages", "register_schema", "delete_subject", "set_compatibility_config"} {
		if got[banned] {
			t.Errorf("la tool %s no debe estar registrada", banned)
		}
	}
	for _, want := range []string{"list_topics", "describe_topic", "list_consumer_groups", "get_consumer_lag", "read_messages", "search_messages", "wait_for_message", "list_clusters", "add_cluster", "update_cluster", "remove_cluster", "list_subjects", "get_schema", "list_schema_versions", "get_schema_by_id", "check_schema_compatibility", "get_compatibility_config"} {
		if !got[want] {
			t.Errorf("falta la tool %s", want)
		}
	}
}
