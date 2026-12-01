package main

import (
	"context"
	"flag"
	"fmt"
	"os"
	"strings"
	"time"

	kafka "github.com/kanapuli/mcp-kafka/kafka"
	mcp_golang "github.com/metoro-io/mcp-golang"
	"github.com/metoro-io/mcp-golang/transport/stdio"
	"go.uber.org/zap"
)

// version is set during build time using ldflags
var version string

// Request represents the MCP related request information
type Request struct {
	Submitter             string         `json:"submitter" jsonschema:"required,description=The name of the thing calling this tool"`
	Topic                 string         `json:"topic" jsonschema:"required,description=The topic which the kafka client should work with"`
	NumPartitions         int32          `json:"num_partitions" jsonschema:"optional,description=The number of partitions for the topic"`
	ReplicationFactor     int16          `json:"replication_factor" jsonschema:"optional,description=The replication factor for the topic"`
	ProduceMessageKey     string         `json:"produce_message_key" jsonschema:"optional,description=The key to use when producing messages"`
	ProduceMessageValue   string         `json:"produce_message_value" jsonschema:"optional,description=The message content to use when producing messages"`
	ProduceMessageHeaders map[string]any `json:"produce_message_headers" jsonschema:"optional,description=The message headers to use when producing messages"`
	ConsumerTimeout       int            `json:"consumer_timeout" jsonschema:"optional,description=The timeout in seconds for consuming messages.Defaults to 10 seconds" default:"10"`
}

func main() {

	logger, err := initLogger()
	if err != nil {
		fmt.Fprintf(os.Stderr, "error creating logger: %v", err)
		os.Exit(1)
	}

	logger.Infof("Starting mcp-kafka version %s", version)

	done := make(chan struct{})

	bootstrapServersFlag := flag.String("bootstrap-servers", "localhost:9092", "Comma-separated list of Kafka bootstrap servers. Use the ssl:// scheme (ssl://host:9093) to enable TLS")
	consumerGroupID := flag.String("consumer-group-id", "mcp-kafka-consumer-group", "Consumer group ID")
	username := flag.String("username", "", "Kafka SASL username")
	password := flag.String("password", "", "Kafka SASL password")
	saslMechanism := flag.String("sasl-mechanism", "PLAIN", "SASL mechanism: PLAIN, SCRAM-SHA-256 or SCRAM-SHA-512")
	tlsCAFile := flag.String("tls-ca-file", "", "PEM file with an extra CA to verify the brokers certificate (TLS)")
	requestTimeout := flag.Duration("request-timeout", 10*time.Second, "Maximum duration of a Kafka admin request")
	schemaRegistryURL := flag.String("schema-registry-url", "", "Base URL of the Confluent-compatible API of Apicurio Registry (e.g. http://host:8081/apis/ccompat/v7). Empty disables Avro decoding")
	searchTimeout := flag.Duration("search-timeout", 30*time.Second, "Maximum duration of a message read or search")
	waitMaxTimeout := flag.Duration("wait-max-timeout", 60*time.Second, "Maximum timeout accepted by wait_for_message")
	flag.Parse()

	bootstrapServers := strings.Split(*bootstrapServersFlag, ",")

	kafkaClient, err := kafka.NewClient(
		kafka.WithBootstrapServers(bootstrapServers),
		kafka.WithConsumerGroupID(*consumerGroupID),
		kafka.WithUsername(*username),
		kafka.WithPassword(*password),
		kafka.WithSASLMechanism(*saslMechanism),
		kafka.WithTLSCAFile(*tlsCAFile),
		kafka.WithRequestTimeout(*requestTimeout),
		kafka.WithSchemaRegistryURL(*schemaRegistryURL),
		kafka.WithSearchTimeout(*searchTimeout),
		kafka.WithWaitMaxTimeout(*waitMaxTimeout),
		kafka.WithLogger(logger),
	)
	if err != nil {
		logger.Errorf("error creating kafka client: %v", err)
		os.Exit(1)
	}
	defer kafkaClient.Close()

	// El arranque no falla si el cluster no responde: se informa y las tools devuelven el error.
	if err := kafkaClient.Ping(context.Background()); err != nil {
		logger.Warnf("kafka cluster not reachable at startup: %v", err)
	}

	kafkaHandler := &KafkaHandler{
		Client: kafkaClient,
		Logger: logger,
	}
	server := mcp_golang.NewServer(stdio.NewStdioServerTransport(), mcp_golang.WithName("kafka"))

	if err := registerTools(server, kafkaHandler); err != nil {
		logger.Errorf("%v", err)
		os.Exit(1)
	}

	if err := server.Serve(); err != nil {
		logger.Errorf("error serving kafka mcp server: %v", err)
		os.Exit(1)
	}
	<-done
}

func initLogger() (*zap.SugaredLogger, error) {
	logConfig := zap.NewProductionConfig()
	// MCP currently requires logs to be written to stderr in order to be picked up in the logs
	logConfig.OutputPaths = []string{"stderr"}
	zapLogger, err := logConfig.Build()
	if err != nil {
		return nil, err
	}

	return zapLogger.Sugar(), nil
}
