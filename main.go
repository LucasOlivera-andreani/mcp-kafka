package main

import (
	"flag"
	"fmt"
	"os"
	"time"

	"github.com/kanapuli/mcp-kafka/catalog"
	mcp_golang "github.com/metoro-io/mcp-golang"
	"github.com/metoro-io/mcp-golang/transport/stdio"
	"go.uber.org/zap"
)

// version is set during build time using ldflags
var version string

// Request represents the MCP related request information
type Request struct {
	Cluster string `json:"cluster" jsonschema:"required,description=Nombre del cluster del catálogo (ver list_clusters)"`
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

	consumerGroupID := flag.String("consumer-group-id", "mcp-kafka-consumer-group", "Consumer group ID")
	requestTimeout := flag.Duration("request-timeout", 10*time.Second, "Maximum duration of a Kafka admin request")
	searchTimeout := flag.Duration("search-timeout", 30*time.Second, "Maximum duration of a message read or search")
	waitMaxTimeout := flag.Duration("wait-max-timeout", 60*time.Second, "Maximum timeout accepted by wait_for_message")
	clustersFile := flag.String("clusters-file", "", "JSON file with the user cluster catalog (overrides and extra clusters). Defaults to <user config dir>/mcp-kafka/clusters.json. Connections are defined in the cluster catalog, not by flags")
	flag.Parse()

	catalogPath := *clustersFile
	if catalogPath == "" {
		catalogPath, err = catalog.DefaultPath()
		if err != nil {
			logger.Errorf("%v", err)
			os.Exit(1)
		}
	}
	registry := catalog.New(catalogPath, logger)
	pool := NewClientPool(registry, clientSettings{
		ConsumerGroupID: *consumerGroupID,
		RequestTimeout:  *requestTimeout,
		SearchTimeout:   *searchTimeout,
		WaitMaxTimeout:  *waitMaxTimeout,
	}, logger)
	defer pool.Close()

	kafkaHandler := &KafkaHandler{
		Pool:     pool,
		Registry: registry,
		Logger:   logger,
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
