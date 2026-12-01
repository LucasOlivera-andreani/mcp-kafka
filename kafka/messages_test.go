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

type testRec struct {
	part  int32
	key   string
	value string // "" con nilValue=true produce tombstone
	nilV  bool
	raw   []byte
}

func newMsgClient(t *testing.T, opts ...kafkaOptions) *Client {
	t.Helper()
	requireBroker(t, "localhost:9092")
	base := []kafkaOptions{WithBootstrapServers([]string{"localhost:9092"}), WithRequestTimeout(10 * time.Second)}
	c, err := NewClient(append(base, opts...)...)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.Close() })
	return c
}

func newTopic(t *testing.T, c *Client, parts int32, recs ...testRec) string {
	t.Helper()
	topic := fmt.Sprintf("test-msg-%d", time.Now().UnixNano())
	if err := c.CreateTopic(context.Background(), topic, parts, 1); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = c.DeleteTopic(context.Background(), topic) })
	for i := 0; i < 50; i++ {
		if _, err := c.DescribeTopic(context.Background(), topic); err == nil {
			break
		}
		time.Sleep(100 * time.Millisecond)
	}
	produce(t, c, topic, recs...)
	return topic
}

func produce(t *testing.T, c *Client, topic string, recs ...testRec) {
	t.Helper()
	if len(recs) == 0 {
		return
	}
	p, err := c.newReader(kgo.RecordPartitioner(kgo.ManualPartitioner()))
	if err != nil {
		t.Fatal(err)
	}
	defer p.Close()
	for _, r := range recs {
		rec := &kgo.Record{Topic: topic, Partition: r.part, Key: []byte(r.key), Value: []byte(r.value)}
		if r.key == "" {
			rec.Key = nil
		}
		if r.nilV {
			rec.Value = nil
		}
		if r.raw != nil {
			rec.Value = r.raw
		}
		if err := p.ProduceSync(context.Background(), rec).FirstErr(); err != nil {
			t.Fatal(err)
		}
	}
}

func seq(n int, part int32, prefix string) []testRec {
	out := make([]testRec, n)
	for i := range out {
		out[i] = testRec{part: part, key: fmt.Sprintf("%s-%d", prefix, i), value: fmt.Sprintf(`{"n":%d,"tag":"%s"}`, i, prefix)}
	}
	return out
}

func TestReadByOffset(t *testing.T) { // ES_SPEC1_001 + regresión de offsets (4.18)
	c := newMsgClient(t)
	topic := newTopic(t, c, 1, seq(20, 0, "r")...)

	group := "grp-read-" + fmt.Sprint(time.Now().UnixNano())
	offs := kadm.Offsets{}
	offs.Add(kadm.Offset{Topic: topic, Partition: 0, At: 3})
	if resp, err := c.admin.CommitOffsets(context.Background(), group, offs); err != nil || resp.Error() != nil {
		t.Fatal(err, resp.Error())
	}

	res, err := c.ReadMessages(context.Background(), topic, 0, 5, 10)
	if err != nil {
		t.Fatal(err)
	}
	if res.Count != 10 || res.Messages[0].Offset != 5 || res.Messages[9].Offset != 14 {
		t.Fatalf("lectura inesperada: count=%d first=%d", res.Count, res.Messages[0].Offset)
	}
	m := res.Messages[0]
	if m.Topic != topic || m.Key == nil || *m.Key != "r-5" || m.Value == nil || m.Timestamp.IsZero() {
		t.Fatalf("campos incompletos: %+v", m)
	}

	lag, err := c.ConsumerLag(context.Background(), group, topic)
	if err != nil || lag.Partitions[0].Committed != 3 {
		t.Fatalf("la lectura no debe alterar offsets de grupos: %+v %v", lag, err)
	}
}

func TestReadInvalidOffsetOrPartition(t *testing.T) { // ES_SPEC1_002
	c := newMsgClient(t)
	topic := newTopic(t, c, 1, seq(5, 0, "r")...)
	if _, err := c.ReadMessages(context.Background(), topic, 0, 999, 5); err == nil || !strings.Contains(err.Error(), "rango válido") {
		t.Fatalf("offset fuera de rango: %v", err)
	}
	if _, err := c.ReadMessages(context.Background(), topic, 7, 0, 5); err == nil || !strings.Contains(err.Error(), "no existe") {
		t.Fatalf("partición inexistente: %v", err)
	}
}

func TestReadEmptyTopic(t *testing.T) { // ES_SPEC1_003
	c := newMsgClient(t)
	topic := newTopic(t, c, 1)
	res, err := c.ReadMessages(context.Background(), topic, 0, 0, 5)
	if err != nil || !res.NoResults || res.Count != 0 {
		t.Fatalf("topic vacío: %+v %v", res, err)
	}
}

func TestSearchByKey(t *testing.T) { // ES_SPEC1_004 y 005
	c := newMsgClient(t)
	recs := append(seq(10, 0, "a"), seq(10, 1, "b")...)
	recs = append(recs, testRec{part: 0, key: "ABC", value: "x1"}, testRec{part: 1, key: "ABC", value: "x2"})
	topic := newTopic(t, c, 2, recs...)

	key := "ABC"
	res, err := c.SearchMessages(context.Background(), SearchParams{Topic: topic, Key: &key})
	if err != nil || res.Count != 2 || res.Truncated {
		t.Fatalf("key encontrada: %+v %v", res, err)
	}
	if res.Messages[0].Partition == res.Messages[1].Partition {
		t.Fatal("las coincidencias deben provenir de distintas particiones")
	}

	missing := "NO-EXISTE"
	res, err = c.SearchMessages(context.Background(), SearchParams{Topic: topic, Key: &missing})
	if err != nil || !res.NoResults || res.Truncated {
		t.Fatalf("key inexistente: %+v %v", res, err)
	}
}

func TestSearchContentFilters(t *testing.T) { // ES_SPEC1_006, 007 y 014
	c := newMsgClient(t)
	topic := newTopic(t, c, 1,
		testRec{part: 0, key: "k1", value: `{"order":"pedido-123"}`},
		testRec{part: 0, key: "k2", value: `{"order":"pedido-456"}`},
		testRec{part: 0, key: "k3", value: "texto plano PEDIDO-123"},
		testRec{part: 0, key: "k4", nilV: true},
		testRec{part: 0, key: "k5", raw: []byte{0, 0, 0, 0, 9, 1, 2}},
	)
	ctx := context.Background()

	res, err := c.SearchMessages(ctx, SearchParams{Topic: topic, Contains: "pedido-123"})
	if err != nil || res.Count != 1 || *res.Messages[0].Key != "k1" {
		t.Fatalf("contiene (sensible a mayúsculas): %+v %v", res, err)
	}

	res, err = c.SearchMessages(ctx, SearchParams{Topic: topic, NotContains: "pedido-123"})
	if err != nil {
		t.Fatal(err)
	}
	keys := []string{}
	for _, m := range res.Messages {
		keys = append(keys, *m.Key)
	}
	if strings.Join(keys, ",") != "k2,k3" {
		t.Fatalf("no contiene debe excluir nulos y no interpretables, got %v", keys)
	}

	res, _ = c.SearchMessages(ctx, SearchParams{Topic: topic, Contains: "texto"})
	if res.Count != 1 || res.Messages[0].ValueFormat != FormatText {
		t.Fatalf("texto: %+v", res)
	}

	if _, err := c.SearchMessages(ctx, SearchParams{Topic: topic}); err == nil {
		t.Fatal("una búsqueda sin filtros debe rechazarse")
	}
}

func TestSearchFullAndLimit(t *testing.T) { // ES_SPEC1_008 y 009
	c := newMsgClient(t)
	recs := append(seq(300, 0, "big"), seq(300, 1, "big")...)
	topic := newTopic(t, c, 2, recs...)
	ctx := context.Background()

	res, err := c.SearchMessages(ctx, SearchParams{Topic: topic, Contains: `"n":299`, MaxResults: 10})
	if err != nil {
		t.Fatal(err)
	}
	if res.Truncated || res.Count != 2 {
		t.Fatalf("recorrido completo: truncated=%v count=%d", res.Truncated, res.Count)
	}
	for _, p := range res.Partitions {
		if !p.Complete || p.LastOffset != 299 {
			t.Fatalf("progreso por partición: %+v", p)
		}
	}

	res, err = c.SearchMessages(ctx, SearchParams{Topic: topic, Contains: "big", MaxResults: 5})
	if err != nil {
		t.Fatal(err)
	}
	if !res.Truncated || res.Count != 5 {
		t.Fatalf("corte por límite: truncated=%v count=%d", res.Truncated, res.Count)
	}
	if res.Partitions[0].LastOffset < 0 {
		t.Fatalf("debe informar el último offset recorrido: %+v", res.Partitions)
	}
}

func TestSearchCancellation(t *testing.T) { // ES_SPEC1_010
	c := newMsgClient(t)
	topic := newTopic(t, c, 1, seq(50, 0, "c")...)
	ctx, cancel := context.WithCancel(context.Background())
	cancel()
	start := time.Now()
	_, err := c.SearchMessages(ctx, SearchParams{Topic: topic, Contains: "c"})
	if err == nil {
		t.Fatal("se esperaba error por cancelación")
	}
	if time.Since(start) > 3*time.Second {
		t.Fatal("la cancelación debe cortar rápido")
	}
}

func TestWaitForMessage(t *testing.T) { // ES_SPEC1_011, 012 y 013
	c := newMsgClient(t, WithWaitMaxTimeout(3*time.Second))
	topic := newTopic(t, c, 2, testRec{part: 0, key: "viejo", value: "ya estaba"})

	go func() {
		time.Sleep(800 * time.Millisecond)
		produce(t, c, topic, testRec{part: 1, key: "ABC", value: "nuevo"})
	}()
	res, err := c.WaitForMessage(context.Background(), topic, "ABC", 3*time.Second, nil, nil)
	if err != nil || !res.Found || res.Messages[0].Partition != 1 {
		t.Fatalf("publicado en plazo: %+v %v", res, err)
	}

	res, err = c.WaitForMessage(context.Background(), topic, "viejo", 1*time.Second, nil, nil)
	if err != nil || res.Found {
		t.Fatalf("desde 'ahora' no debe ver mensajes previos: %+v %v", res, err)
	}

	zero := int64(0)
	res, err = c.WaitForMessage(context.Background(), topic, "viejo", 1*time.Second, &zero, nil)
	if err != nil || !res.Found {
		t.Fatalf("desde offset 0 debe encontrarlo: %+v %v", res, err)
	}

	res, err = c.WaitForMessage(context.Background(), topic, "nadie", 30*time.Second, nil, nil)
	if err != nil || res.Found || !res.TimeoutCapped || res.EffectiveTimeout != "3s" {
		t.Fatalf("timeout debe limitarse al máximo: %+v %v", res, err)
	}
}

func TestMatchContent(t *testing.T) {
	text := Message{ValueFormat: FormatText}
	null := Message{ValueFormat: FormatNull}
	undecoded := Message{ValueFormat: FormatAvro, DecodeError: "x"}
	cases := []struct {
		name string
		m    Message
		full string
		c, n string
		want bool
	}{
		{"contiene", text, "a pedido-1 b", "pedido-1", "", true},
		{"mayúsculas", text, "PEDIDO-1", "pedido-1", "", false},
		{"no contiene ok", text, "otro", "", "pedido-1", true},
		{"no contiene falla", text, "pedido-1", "", "pedido-1", false},
		{"nulo excluido de no contiene", null, "", "", "x", false},
		{"no interpretable excluido", undecoded, "", "", "x", false},
	}
	for _, c := range cases {
		if got := matchContent(c.m, c.full, c.c, c.n); got != c.want {
			t.Errorf("%s: got %v", c.name, got)
		}
	}
}
