// Carga un schema Avro de prueba en Apicurio (API ccompat) y publica mensajes
// Avro con formato Confluent en un topic. Solo para el entorno local de pruebas.
//
//	go run ./tools/loadavro -registry http://localhost:8081/apis/ccompat/v7 -brokers localhost:9092 -topic test-avro
package main

import (
	"bytes"
	"context"
	"encoding/binary"
	"encoding/json"
	"flag"
	"fmt"
	"net/http"
	"os"
	"time"

	"github.com/hamba/avro/v2"
	"github.com/twmb/franz-go/pkg/kadm"
	"github.com/twmb/franz-go/pkg/kgo"
)

const orderSchema = `{"type":"record","name":"Order","namespace":"test","fields":[{"name":"id","type":"string"},{"name":"amount","type":"double"}]}`

func main() {
	registry := flag.String("registry", "http://localhost:8081/apis/ccompat/v7", "base ccompat del registry")
	brokers := flag.String("brokers", "localhost:9092", "brokers")
	topic := flag.String("topic", "test-avro", "topic destino")
	n := flag.Int("n", 5, "cantidad de mensajes")
	flag.Parse()
	if err := run(*registry, *brokers, *topic, *n); err != nil {
		fmt.Fprintln(os.Stderr, "error:", err)
		os.Exit(1)
	}
}

func run(registry, brokers, topic string, n int) error {
	ctx, cancel := context.WithTimeout(context.Background(), 60*time.Second)
	defer cancel()

	id, err := register(registry, topic+"-value")
	if err != nil {
		return err
	}
	schema := avro.MustParse(orderSchema)

	cl, err := kgo.NewClient(kgo.SeedBrokers(brokers))
	if err != nil {
		return err
	}
	defer cl.Close()
	_, _ = kadm.NewClient(cl).CreateTopic(ctx, 1, 1, nil, topic)

	for i := 0; i < n; i++ {
		body, err := avro.Marshal(schema, map[string]any{"id": fmt.Sprintf("order-%d", i), "amount": float64(i) * 10.5})
		if err != nil {
			return err
		}
		val := make([]byte, 5)
		binary.BigEndian.PutUint32(val[1:5], uint32(id))
		val = append(val, body...)
		rec := &kgo.Record{Topic: topic, Key: []byte(fmt.Sprintf("order-%d", i)), Value: val}
		if err := cl.ProduceSync(ctx, rec).FirstErr(); err != nil {
			return err
		}
	}
	fmt.Printf("schema id %d registrado; %d mensajes publicados en %s\n", id, n, topic)
	return nil
}

func register(registry, subject string) (int, error) {
	payload, _ := json.Marshal(map[string]string{"schema": orderSchema})
	resp, err := http.Post(fmt.Sprintf("%s/subjects/%s/versions", registry, subject), "application/vnd.schemaregistry.v1+json", bytes.NewReader(payload))
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()
	var out struct {
		ID int `json:"id"`
	}
	if resp.StatusCode != http.StatusOK {
		return 0, fmt.Errorf("el registry respondió %d", resp.StatusCode)
	}
	if err := json.NewDecoder(resp.Body).Decode(&out); err != nil {
		return 0, err
	}
	return out.ID, nil
}
