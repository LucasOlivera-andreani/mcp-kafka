package main

import (
	"context"
	"fmt"
	"strings"
	"sync"
	"time"

	"github.com/kanapuli/mcp-kafka/catalog"
	kafka "github.com/kanapuli/mcp-kafka/kafka"
	"go.uber.org/zap"
)

// clientSettings son las opciones globales que se aplican a todos los clusters.
type clientSettings struct {
	ConsumerGroupID string
	RequestTimeout  time.Duration
	SearchTimeout   time.Duration
	WaitMaxTimeout  time.Duration
}

// ClientPool crea los clientes de cada cluster bajo demanda y los reutiliza.
type ClientPool struct {
	mu         sync.Mutex
	registry   *catalog.Registry
	settings   clientSettings
	logger     *zap.SugaredLogger
	clients    map[string]*kafka.Client
	registries map[string]*kafka.RegistryClient
}

// NewClientPool crea un pool vacío: no abre conexiones hasta el primer uso.
func NewClientPool(registry *catalog.Registry, settings clientSettings, logger *zap.SugaredLogger) *ClientPool {
	return &ClientPool{registry: registry, settings: settings, logger: logger, clients: map[string]*kafka.Client{}, registries: map[string]*kafka.RegistryClient{}}
}

// Registry devuelve el cliente del Schema Registry del cluster, creándolo en el primer uso.
func (p *ClientPool) Registry(name string) (*kafka.RegistryClient, error) {
	cluster, err := p.registry.Resolve(name)
	if err != nil {
		return nil, err
	}
	if cluster.SchemaRegistryURL == "" {
		return nil, fmt.Errorf("el cluster %q no tiene registry configurado (schema_registry_url); use update_cluster para agregarlo", name)
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if r, ok := p.registries[name]; ok {
		return r, nil
	}
	r := kafka.NewRegistryClient(name, cluster.SchemaRegistryURL)
	p.registries[name] = r
	return r, nil
}

// Get devuelve el cliente del cluster, creándolo en el primer uso.
func (p *ClientPool) Get(_ context.Context, name string) (*kafka.Client, error) {
	cluster, err := p.registry.Resolve(name)
	if err != nil {
		return nil, err
	}
	p.mu.Lock()
	defer p.mu.Unlock()
	if c, ok := p.clients[name]; ok {
		return c, nil
	}
	c, err := kafka.NewClient(
		kafka.WithBootstrapServers(strings.Split(cluster.BootstrapServers, ",")),
		kafka.WithConsumerGroupID(p.settings.ConsumerGroupID),
		kafka.WithTLSCAFile(cluster.TLSCAFile),
		kafka.WithRequestTimeout(p.settings.RequestTimeout),
		kafka.WithSchemaRegistryURL(cluster.SchemaRegistryURL),
		kafka.WithSearchTimeout(p.settings.SearchTimeout),
		kafka.WithWaitMaxTimeout(p.settings.WaitMaxTimeout),
		kafka.WithLogger(p.logger),
	)
	if err != nil {
		p.logger.Errorw("kafka.connect_failed", "cluster", name, "error", err.Error())
		return nil, fmt.Errorf("cluster %q: %w", name, err)
	}
	p.clients[name] = c
	p.logger.Infow("catalog.client.created", "cluster", name)
	return c, nil
}

// Invalidate cierra y olvida el cliente de un cluster (tras update o remove).
func (p *ClientPool) Invalidate(name string) {
	p.mu.Lock()
	defer p.mu.Unlock()
	delete(p.registries, name)
	if c, ok := p.clients[name]; ok {
		c.Close()
		delete(p.clients, name)
		p.logger.Infow("catalog.client.closed", "cluster", name)
	}
}

// Close cierra todos los clientes.
func (p *ClientPool) Close() {
	p.mu.Lock()
	defer p.mu.Unlock()
	p.registries = map[string]*kafka.RegistryClient{}
	for name, c := range p.clients {
		c.Close()
		delete(p.clients, name)
	}
}
