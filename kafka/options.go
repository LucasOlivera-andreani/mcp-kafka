package kafka

import (
	"errors"
	"fmt"
	"strings"
	"time"

	"go.uber.org/zap"
)

type kafkaOptions func(client *Client) error

// WithBootstrapServers sets the bootstrap servers for the client.
// Admite el esquema ssl:// para activar TLS.
func WithBootstrapServers(servers []string) kafkaOptions {
	return func(c *Client) error {
		addrs, useTLS, err := ParseBrokers(servers)
		if err != nil {
			return err
		}
		c.bootstrapServers = addrs
		c.useTLS = useTLS
		return nil
	}
}

// WithUsername sets the username for the client.
func WithUsername(username string) kafkaOptions {
	return func(c *Client) error {
		c.username = username
		return nil
	}
}

// WithPassword sets the password for the client.
func WithPassword(password string) kafkaOptions {
	return func(c *Client) error {
		c.password = password
		return nil
	}
}

// WithSASLMechanism sets the SASL mechanism: PLAIN, SCRAM-SHA-256 or SCRAM-SHA-512.
func WithSASLMechanism(mechanism string) kafkaOptions {
	return func(c *Client) error {
		m := strings.ToUpper(strings.TrimSpace(mechanism))
		switch m {
		case "", "PLAIN", "SCRAM-SHA-256", "SCRAM-SHA-512":
			c.saslMechanism = m
			return nil
		}
		return fmt.Errorf("mecanismo SASL no soportado: %q", mechanism)
	}
}

// WithTLSCAFile sets an extra CA file (PEM) used to verify the brokers certificate.
func WithTLSCAFile(path string) kafkaOptions {
	return func(c *Client) error {
		c.tlsCAFile = path
		return nil
	}
}

// WithRequestTimeout sets the maximum duration of an admin operation.
func WithRequestTimeout(d time.Duration) kafkaOptions {
	return func(c *Client) error {
		if d <= 0 {
			return errors.New("request timeout must be positive")
		}
		c.requestTimeout = d
		return nil
	}
}

// WithVerbose sets the verbose flag for the client.
func WithVerbose(verbose bool) kafkaOptions {
	return func(c *Client) error {
		c.verbose = verbose
		return nil
	}
}

func WithConsumerGroupID(id string) kafkaOptions {
	return func(c *Client) error {
		if id == "" {
			id = "mcp-kafka-consumer"
		}
		c.consumerGroupID = id
		return nil
	}
}

func WithLogger(logger *zap.SugaredLogger) kafkaOptions {
	return func(c *Client) error {
		c.logger = logger
		return nil
	}
}

// WithSearchTimeout fija el tiempo máximo de una lectura o búsqueda de mensajes.
func WithSearchTimeout(d time.Duration) kafkaOptions {
	return func(c *Client) error {
		if d <= 0 {
			return errors.New("search timeout must be positive")
		}
		c.searchTimeout = d
		return nil
	}
}

// WithWaitMaxTimeout fija el timeout máximo que admite wait_for_message.
func WithWaitMaxTimeout(d time.Duration) kafkaOptions {
	return func(c *Client) error {
		if d <= 0 {
			return errors.New("wait max timeout must be positive")
		}
		c.waitMax = d
		return nil
	}
}

// WithSchemaRegistryURL configura el registry (API ccompat, sin autenticación) para decodificar Avro.
// Vacío deja los values Avro sin decodificar.
func WithSchemaRegistryURL(url string) kafkaOptions {
	return func(c *Client) error {
		c.schemaRegistryURL = strings.TrimSpace(url)
		return nil
	}
}
