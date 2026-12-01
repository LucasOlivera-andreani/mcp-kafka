package main

import "testing"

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
	for _, banned := range []string{"create_topic", "delete_topic", "produce_message", "consume_messages"} {
		if got[banned] {
			t.Errorf("la tool %s no debe estar registrada", banned)
		}
	}
	for _, want := range []string{"list_topics", "describe_topic", "list_consumer_groups", "get_consumer_lag", "read_messages", "search_messages", "wait_for_message"} {
		if !got[want] {
			t.Errorf("falta la tool %s", want)
		}
	}
}
