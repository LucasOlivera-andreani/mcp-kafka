package main

import (
	"context"
	"encoding/json"
	"fmt"
	"time"

	"github.com/kanapuli/mcp-kafka/catalog"
	mcp_golang "github.com/metoro-io/mcp-golang"
)

// Estas tools modifican el catálogo local de clusters; no aceptan credenciales.

type ListClustersRequest struct{}

type AddClusterRequest struct {
	Name              string `json:"name" jsonschema:"required,description=Nombre único del cluster"`
	BootstrapServers  string `json:"bootstrap_servers" jsonschema:"required,description=Brokers con esquema, ej. SSL://host:443 o PLAINTEXT://host:9092 (separados por coma)"`
	SchemaRegistryURL string `json:"schema_registry_url,omitempty" jsonschema:"description=URL del Schema Registry (Apicurio ccompat) del cluster"`
	TLSCAFile         string `json:"tls_ca_file,omitempty" jsonschema:"description=Ruta a un CA PEM para clusters SSL con CA propia"`
}

type UpdateClusterRequest struct {
	Name              string `json:"name" jsonschema:"required,description=Nombre del cluster a actualizar"`
	BootstrapServers  string `json:"bootstrap_servers,omitempty" jsonschema:"description=Nuevos brokers (vacío conserva el actual)"`
	SchemaRegistryURL string `json:"schema_registry_url,omitempty" jsonschema:"description=Nueva URL de Schema Registry (vacío conserva la actual)"`
	TLSCAFile         string `json:"tls_ca_file,omitempty" jsonschema:"description=Nuevo CA PEM (vacío conserva el actual)"`
}

// rejectCredentials falla si los argumentos traen credenciales: el catálogo nunca las guarda.
func rejectCredentials(data []byte) error {
	var raw map[string]json.RawMessage
	if err := json.Unmarshal(data, &raw); err != nil {
		return err
	}
	for _, k := range []string{"username", "password", "sasl_mechanism"} {
		if _, ok := raw[k]; ok {
			return fmt.Errorf("el catálogo no admite credenciales (%q); no se guardó nada", k)
		}
	}
	return nil
}

func (r *AddClusterRequest) UnmarshalJSON(data []byte) error {
	if err := rejectCredentials(data); err != nil {
		return err
	}
	type plain AddClusterRequest
	return json.Unmarshal(data, (*plain)(r))
}

func (r *UpdateClusterRequest) UnmarshalJSON(data []byte) error {
	if err := rejectCredentials(data); err != nil {
		return err
	}
	type plain UpdateClusterRequest
	return json.Unmarshal(data, (*plain)(r))
}

type RemoveClusterRequest struct {
	Name string `json:"name" jsonschema:"required,description=Nombre del cluster a eliminar (un default solo restaura su valor original)"`
}

func clusterResponse(v any) (*mcp_golang.ToolResponse, error) {
	b, err := json.MarshalIndent(v, "", "  ")
	if err != nil {
		return nil, err
	}
	return mcp_golang.NewToolResponse(mcp_golang.NewTextContent(string(b))), nil
}

func (k *KafkaHandler) ListClusters(ctx context.Context, _ ListClustersRequest) (*mcp_golang.ToolResponse, error) {
	start := time.Now()
	clusters, err := k.Registry.List()
	k.logInvocation("list_clusters", "-", "", start, err, "result_count", len(clusters))
	if err != nil {
		return nil, err
	}
	return clusterResponse(clusters)
}

func (k *KafkaHandler) AddCluster(ctx context.Context, req AddClusterRequest) (*mcp_golang.ToolResponse, error) {
	start := time.Now()
	err := k.Registry.Add(catalog.Cluster{
		Name:              req.Name,
		BootstrapServers:  req.BootstrapServers,
		SchemaRegistryURL: req.SchemaRegistryURL,
		TLSCAFile:         req.TLSCAFile,
	})
	k.logInvocation("add_cluster", req.Name, "", start, err)
	if err != nil {
		return nil, err
	}
	c, err := k.Registry.Resolve(req.Name)
	if err != nil {
		return nil, err
	}
	return clusterResponse(c)
}

func (k *KafkaHandler) UpdateCluster(ctx context.Context, req UpdateClusterRequest) (*mcp_golang.ToolResponse, error) {
	start := time.Now()
	err := k.Registry.Update(req.Name, req.BootstrapServers, req.SchemaRegistryURL, req.TLSCAFile)
	k.logInvocation("update_cluster", req.Name, "", start, err)
	if err != nil {
		return nil, err
	}
	k.Pool.Invalidate(req.Name)
	c, err := k.Registry.Resolve(req.Name)
	if err != nil {
		return nil, err
	}
	return clusterResponse(c)
}

func (k *KafkaHandler) RemoveCluster(ctx context.Context, req RemoveClusterRequest) (*mcp_golang.ToolResponse, error) {
	start := time.Now()
	err := k.Registry.Remove(req.Name)
	k.logInvocation("remove_cluster", req.Name, "", start, err)
	if err != nil {
		return nil, err
	}
	k.Pool.Invalidate(req.Name)
	return mcp_golang.NewToolResponse(mcp_golang.NewTextContent(fmt.Sprintf("Cluster %s eliminado o restaurado a su default", req.Name))), nil
}
