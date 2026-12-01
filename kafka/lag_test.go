package kafka

import (
	"context"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/twmb/franz-go/pkg/kadm"
	"github.com/twmb/franz-go/pkg/kgo"
)

func lagFixture(t *testing.T) (*Client, string, string) {
	t.Helper()
	requireBroker(t, "localhost:9092")
	c, err := NewClient(WithBootstrapServers([]string{"localhost:9092"}), WithRequestTimeout(10*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })

	ctx := context.Background()
	suffix := fmt.Sprint(time.Now().UnixNano())
	topic, group := "test-lag-"+suffix, "grp-"+suffix
	if err := c.CreateTopic(ctx, topic, 1, 1); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.DeleteTopic(context.Background(), topic) })

	p, err := c.newReader(kgo.RecordPartitioner(kgo.ManualPartitioner()))
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	for i := 0; i < 10; i++ {
		r := &kgo.Record{Topic: topic, Partition: 0, Value: []byte(fmt.Sprintf("m%d", i))}
		if err := p.ProduceSync(ctx, r).FirstErr(); err != nil {
			t.Fatal(err)
		}
	}
	return c, topic, group
}

func commit(t *testing.T, c *Client, group, topic string, at int64) {
	t.Helper()
	offs := kadm.Offsets{}
	offs.Add(kadm.Offset{Topic: topic, Partition: 0, At: at})
	if _, err := c.admin.CommitOffsets(context.Background(), group, offs); err != nil {
		t.Fatal(err)
	}
}

func TestIntegrationConsumerLag(t *testing.T) {
	c, topic, group := lagFixture(t)
	ctx := context.Background()

	// ES_SPEC2_001: lag = end - committed
	commit(t, c, group, topic, 4)
	lag, err := c.ConsumerLag(ctx, group, "")
	if err != nil {
		t.Fatal(err)
	}
	if lag.NoOffsets || lag.Total != 6 || lag.Partitions[0].End != 10 || lag.Partitions[0].Committed != 4 {
		t.Fatalf("lag inesperado: %+v", lag)
	}

	// ES_SPEC2_002: filtro por topic
	lag, err = c.ConsumerLag(ctx, group, "otro-topic")
	if err != nil || !lag.NoOffsets {
		t.Fatalf("filtro por otro topic debe dar sin offsets: %+v %v", lag, err)
	}
	lag, _ = c.ConsumerLag(ctx, group, topic)
	if len(lag.Partitions) != 1 {
		t.Fatalf("filtro por topic: %+v", lag)
	}

	// ES_SPEC2_005: listado de grupos
	groups, err := c.ListConsumerGroups(ctx, topic)
	if err != nil {
		t.Fatal(err)
	}
	found := false
	for _, g := range groups {
		found = found || g.Name == group
	}
	if !found {
		t.Fatalf("el grupo %s no está en %v", group, groups)
	}
}

func TestIntegrationConsumerLagGroupMissing(t *testing.T) {
	c, _, _ := lagFixture(t)
	// ES_SPEC2_003
	_, err := c.ConsumerLag(context.Background(), "grupo-inexistente-xyz", "")
	if err == nil || !strings.Contains(err.Error(), "no existe") {
		t.Fatalf("se esperaba 'no existe', got %v", err)
	}
}

// ES_SPEC2_004 (sin offsets confirmados) se verifica en TestIntegrationConsumerLag con un topic sin commits del grupo.

func TestConsumerLagBrokerDown(t *testing.T) {
	c, err := NewClient(WithBootstrapServers([]string{"localhost:1"}), WithRequestTimeout(2*time.Second))
	if err != nil {
		t.Fatal(err)
	}
	defer c.Close()
	start := time.Now()
	// ES_SPEC2_006
	if _, err := c.ConsumerLag(context.Background(), "g", ""); err == nil {
		t.Fatal("se esperaba error de conexión")
	}
	if time.Since(start) > 8*time.Second {
		t.Fatal("el error debe llegar dentro del timeout")
	}
}
