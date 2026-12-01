package kafka

import (
	"context"
	"crypto/x509"
	"errors"
	"fmt"
	"net"
	"strings"
	"time"

	"github.com/twmb/franz-go/pkg/kadm"
	"github.com/twmb/franz-go/pkg/kgo"
	"github.com/twmb/franz-go/pkg/sasl"
	"github.com/twmb/franz-go/pkg/sasl/plain"
	"github.com/twmb/franz-go/pkg/sasl/scram"
	"go.uber.org/zap"
)

const defaultRequestTimeout = 10 * time.Second

// Client is a kafka Client
type Client struct {
	kgo              *kgo.Client
	admin            *kadm.Client
	baseOpts         []kgo.Opt
	logger           *zap.SugaredLogger
	bootstrapServers []string
	useTLS           bool
	tlsCAFile        string
	username         string
	password         string
	saslMechanism    string
	verbose          bool
	consumerGroupID  string
	requestTimeout   time.Duration

	schemaRegistryURL string
	decoder           *Decoder
	searchTimeout     time.Duration
	waitMax           time.Duration
}

// Decoder devuelve el decodificador de values configurado para este cliente.
func (c *Client) Decoder() *Decoder { return c.decoder }

// NewClient creates a new kafka client
func NewClient(opts ...kafkaOptions) (*Client, error) {
	client := Client{requestTimeout: defaultRequestTimeout, logger: zap.NewNop().Sugar(),
		searchTimeout: defaultSearchTimeout, waitMax: defaultWaitMax}
	for _, opt := range opts {
		if err := opt(&client); err != nil {
			return nil, err
		}
	}
	if len(client.bootstrapServers) == 0 {
		return nil, errors.New("bootstrap servers cannot be empty")
	}

	kopts := []kgo.Opt{
		kgo.SeedBrokers(client.bootstrapServers...),
		kgo.ClientID("mcp-kafka"),
		kgo.DialTimeout(5 * time.Second),
		kgo.RequestRetries(2),
		kgo.RetryTimeout(client.requestTimeout),
	}

	if client.useTLS {
		tlsCfg, err := buildTLSConfig(client.tlsCAFile)
		if err != nil {
			return nil, err
		}
		kopts = append(kopts, kgo.DialTLSConfig(tlsCfg))
	}

	if client.username != "" || client.password != "" {
		mech, err := newSASL(client.saslMechanism, client.username, client.password)
		if err != nil {
			return nil, err
		}
		kopts = append(kopts, kgo.SASL(mech))
	}

	client.baseOpts = kopts
	cl, err := kgo.NewClient(kopts...)
	if err != nil {
		return nil, err
	}
	client.kgo = cl
	client.admin = kadm.NewClient(cl)
	client.decoder = &Decoder{Logger: client.logger}
	if client.schemaRegistryURL != "" {
		client.decoder.Resolver = NewHTTPSchemaResolver(client.schemaRegistryURL)
	}
	return &client, nil
}

func newSASL(name, user, pass string) (sasl.Mechanism, error) {
	switch name {
	case "", "PLAIN":
		return plain.Auth{User: user, Pass: pass}.AsMechanism(), nil
	case "SCRAM-SHA-256":
		return scram.Auth{User: user, Pass: pass}.AsSha256Mechanism(), nil
	case "SCRAM-SHA-512":
		return scram.Auth{User: user, Pass: pass}.AsSha512Mechanism(), nil
	}
	return nil, fmt.Errorf("mecanismo SASL no soportado: %q", name)
}

// Ping verifica la conectividad con el cluster.
func (c *Client) Ping(ctx context.Context) error {
	ctx, cancel := c.opCtx(ctx)
	defer cancel()
	return c.fail(c.kgo.Ping(ctx))
}

// Close releases the underlying connections.
func (c *Client) Close() error {
	if c.kgo != nil {
		c.kgo.Close()
	}
	return nil
}

// opCtx devuelve un contexto acotado por el timeout de operación.
func (c *Client) opCtx(ctx context.Context) (context.Context, context.CancelFunc) {
	return context.WithTimeout(ctx, c.requestTimeout)
}

// newReader crea un cliente dedicado a una lectura, sin grupo ni commit.
func (c *Client) newReader(extra ...kgo.Opt) (*kgo.Client, error) {
	opts := append(append([]kgo.Opt{}, c.baseOpts...), extra...)
	return kgo.NewClient(opts...)
}

// fail registra las fallas de conexión y traduce los errores de certificado a un mensaje claro.
func (c *Client) fail(err error) error {
	if err == nil {
		return nil
	}
	var unknownAuth x509.UnknownAuthorityError
	var certInvalid x509.CertificateInvalidError
	var hostErr x509.HostnameError
	isCert := errors.As(err, &unknownAuth) || errors.As(err, &certInvalid) ||
		errors.As(err, &hostErr) || strings.Contains(err.Error(), "x509:")
	if isCert {
		err = fmt.Errorf("el certificado del broker no es confiable (revise tls_ca_file del cluster en el catálogo): %w", err)
	}
	var netErr net.Error
	if isCert || errors.Is(err, context.DeadlineExceeded) || errors.As(err, &netErr) ||
		strings.Contains(err.Error(), "unable to dial") {
		c.logger.Errorw("kafka.connect_failed", "brokers", c.bootstrapServers, "tls", c.useTLS, "error", err.Error())
	}
	return err
}
