package main

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	kafka "github.com/kanapuli/mcp-kafka/kafka"
	mcp_golang "github.com/metoro-io/mcp-golang"
)

const clusterParamDesc = "Nombre del cluster del catálogo cuyo registry se consulta (ver list_clusters). Obligatorio: declare siempre el cluster que usa"

// ListSubjectsRequest filtra los subjects del registry de un cluster.
type ListSubjectsRequest struct {
	Cluster string `json:"cluster" jsonschema:"required,description=Nombre del cluster del catálogo cuyo registry se consulta (ver list_clusters). Obligatorio: declare siempre el cluster que usa"`
	Topic   string `json:"topic,omitempty" jsonschema:"description=Filtra los subjects cuyo nombre contiene este texto (coincidencia parcial; ej. orders devuelve orders-value y orders-key)"`
}

// GetSchemaRequest identifica un esquema por topic o por subject.
type GetSchemaRequest struct {
	Cluster    string `json:"cluster" jsonschema:"required,description=Nombre del cluster del catálogo cuyo registry se consulta (ver list_clusters). Obligatorio: declare siempre el cluster que usa"`
	Topic      string `json:"topic,omitempty" jsonschema:"description=Topic; se consulta el subject <topic>-value. Excluyente con subject"`
	Subject    string `json:"subject,omitempty" jsonschema:"description=Subject exacto del registry. Excluyente con topic"`
	Version    string `json:"version,omitempty" jsonschema:"description=Versión (entero positivo) o latest. Por defecto latest"`
	IncludeKey bool   `json:"include_key,omitempty" jsonschema:"description=Con topic, incluye también el esquema de la clave (<topic>-key)"`
}

// ListSchemaVersionsRequest identifica un subject.
type ListSchemaVersionsRequest struct {
	Cluster string `json:"cluster" jsonschema:"required,description=Nombre del cluster del catálogo cuyo registry se consulta (ver list_clusters). Obligatorio: declare siempre el cluster que usa"`
	Subject string `json:"subject" jsonschema:"required,description=Subject exacto del registry (ej. orders-value)"`
}

// GetSchemaByIDRequest identifica un esquema por su id global.
type GetSchemaByIDRequest struct {
	Cluster  string `json:"cluster" jsonschema:"required,description=Nombre del cluster del catálogo cuyo registry se consulta (ver list_clusters). Obligatorio: declare siempre el cluster que usa"`
	SchemaID int    `json:"schema_id" jsonschema:"required,description=Id del esquema (los 4 bytes posteriores al byte mágico del mensaje Avro con formato Confluent)"`
}

// CheckSchemaCompatibilityRequest verifica un esquema candidato sin registrarlo.
type CheckSchemaCompatibilityRequest struct {
	Cluster string `json:"cluster" jsonschema:"required,description=Nombre del cluster del catálogo cuyo registry se consulta (ver list_clusters). Obligatorio: declare siempre el cluster que usa"`
	Subject string `json:"subject" jsonschema:"required,description=Subject contra el que se verifica (ej. orders-value)"`
	Schema  string `json:"schema" jsonschema:"required,description=Esquema Avro candidato como texto JSON. No se registra"`
	Version string `json:"version,omitempty" jsonschema:"description=Versión de referencia (entero positivo) o latest. Por defecto latest"`
}

// GetCompatibilityConfigRequest consulta el nivel de compatibilidad.
type GetCompatibilityConfigRequest struct {
	Cluster string `json:"cluster" jsonschema:"required,description=Nombre del cluster del catálogo cuyo registry se consulta (ver list_clusters). Obligatorio: declare siempre el cluster que usa"`
	Subject string `json:"subject,omitempty" jsonschema:"description=Subject a consultar; sin él se devuelve el nivel global"`
}

func textResponse(s string) *mcp_golang.ToolResponse {
	return mcp_golang.NewToolResponse(mcp_golang.NewTextContent(s))
}

// ListSubjects lista los subjects del registry del cluster.
func (k *KafkaHandler) ListSubjects(ctx context.Context, req ListSubjectsRequest) (*mcp_golang.ToolResponse, error) {
	start := time.Now()
	r, err := k.Pool.Registry(req.Cluster)
	if err != nil {
		return nil, err
	}
	subjects, err := r.Subjects(ctx)
	if err == nil && req.Topic != "" {
		filtered := subjects[:0:0]
		for _, s := range subjects {
			if strings.Contains(s, req.Topic) {
				filtered = append(filtered, s)
			}
		}
		subjects = filtered
	}
	k.logInvocation("list_subjects", req.Cluster, req.Topic, start, err, "result_count", len(subjects))
	if err != nil {
		return nil, err
	}
	if len(subjects) == 0 {
		return textResponse(fmt.Sprintf("El registry del cluster %q no tiene subjects%s.", req.Cluster, filterSuffix(req.Topic))), nil
	}
	sort.Strings(subjects)
	var b strings.Builder
	fmt.Fprintf(&b, "Cluster: %s\nSubjects: %d\n", req.Cluster, len(subjects))
	for _, s := range subjects {
		fmt.Fprintf(&b, "- %s\n", s)
	}
	if req.Topic != "" {
		fmt.Fprintf(&b, "Nota: el filtro %q es por coincidencia parcial del nombre y puede incluir topics con prefijo común.\n", req.Topic)
	}
	return textResponse(b.String()), nil
}

func filterSuffix(topic string) string {
	if topic == "" {
		return ""
	}
	return fmt.Sprintf(" que coincidan con %q", topic)
}

// GetSchema devuelve un esquema Avro por topic o subject.
func (k *KafkaHandler) GetSchema(ctx context.Context, req GetSchemaRequest) (*mcp_golang.ToolResponse, error) {
	start := time.Now()
	r, err := k.Pool.Registry(req.Cluster)
	if err != nil {
		return nil, err
	}
	var out *mcp_golang.ToolResponse
	switch {
	case req.Topic == "" && req.Subject == "":
		err = errors.New("indique topic o subject")
	case req.Topic != "" && req.Subject != "":
		err = errors.New("topic y subject son excluyentes: indique solo uno")
	default:
		out, err = k.getSchema(ctx, r, req)
	}
	k.logInvocation("get_schema", req.Cluster, req.Topic, start, err, "subject", req.Subject)
	if err != nil {
		return nil, err
	}
	return out, nil
}

func (k *KafkaHandler) getSchema(ctx context.Context, r *kafka.RegistryClient, req GetSchemaRequest) (*mcp_golang.ToolResponse, error) {
	subject := req.Subject
	if req.Topic != "" {
		subject = req.Topic + "-value"
	}
	info, err := r.Schema(ctx, subject, req.Version)
	if err != nil {
		if req.Topic != "" && strings.HasPrefix(err.Error(), "el subject") {
			return nil, fmt.Errorf("%w; el topic %q no tiene el subject %q: use list_subjects con topic %q para ver los subjects disponibles", err, req.Topic, subject, req.Topic)
		}
		return nil, err
	}
	var b strings.Builder
	writeSchema(&b, req.Cluster, info.Subject, info.Version, info.ID, info.Schema)
	if req.Topic != "" && req.IncludeKey {
		keyInfo, kerr := r.Schema(ctx, req.Topic+"-key", req.Version)
		switch {
		case kerr == nil:
			b.WriteString("\n")
			writeSchema(&b, req.Cluster, keyInfo.Subject, keyInfo.Version, keyInfo.ID, keyInfo.Schema)
		case strings.Contains(kerr.Error(), "no existe"):
			fmt.Fprintf(&b, "\nEl topic %q no tiene subject de clave (%s-key) en el cluster %q.\n", req.Topic, req.Topic, req.Cluster)
		default:
			return nil, kerr
		}
	}
	return textResponse(b.String()), nil
}

func writeSchema(b *strings.Builder, cluster, subject string, version, id int, schema string) {
	fmt.Fprintf(b, "Cluster: %s\nSubject: %s\nVersión: %d\nschema_id: %d\nEsquema:\n%s\n", cluster, subject, version, id, schema)
}

// ListSchemaVersions lista las versiones de un subject con su schema_id.
func (k *KafkaHandler) ListSchemaVersions(ctx context.Context, req ListSchemaVersionsRequest) (*mcp_golang.ToolResponse, error) {
	start := time.Now()
	r, err := k.Pool.Registry(req.Cluster)
	if err != nil {
		return nil, err
	}
	versions, err := r.Versions(ctx, req.Subject)
	k.logInvocation("list_schema_versions", req.Cluster, "", start, err, "subject", req.Subject, "result_count", len(versions))
	if err != nil {
		return nil, err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Cluster: %s\nSubject: %s\nVersiones: %d\n", req.Cluster, req.Subject, len(versions))
	for _, v := range versions {
		fmt.Fprintf(&b, "- versión %d (schema_id %d)\n", v.Version, v.ID)
	}
	return textResponse(b.String()), nil
}

// GetSchemaByID devuelve el esquema de un schema_id.
func (k *KafkaHandler) GetSchemaByID(ctx context.Context, req GetSchemaByIDRequest) (*mcp_golang.ToolResponse, error) {
	start := time.Now()
	r, err := k.Pool.Registry(req.Cluster)
	if err != nil {
		return nil, err
	}
	schema, err := r.SchemaByID(ctx, req.SchemaID)
	k.logInvocation("get_schema_by_id", req.Cluster, "", start, err, "schema_id", req.SchemaID)
	if err != nil {
		return nil, err
	}
	return textResponse(fmt.Sprintf("Cluster: %s\nschema_id: %d\nEsquema:\n%s\n", req.Cluster, req.SchemaID, schema)), nil
}

// CheckSchemaCompatibility verifica un candidato sin registrarlo.
func (k *KafkaHandler) CheckSchemaCompatibility(ctx context.Context, req CheckSchemaCompatibilityRequest) (*mcp_golang.ToolResponse, error) {
	start := time.Now()
	r, err := k.Pool.Registry(req.Cluster)
	if err != nil {
		return nil, err
	}
	res, err := r.CheckCompatibility(ctx, req.Subject, req.Version, req.Schema)
	k.logInvocation("check_schema_compatibility", req.Cluster, "", start, err, "subject", req.Subject)
	if err != nil {
		return nil, err
	}
	version := req.Version
	if strings.TrimSpace(version) == "" {
		version = "latest"
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Cluster: %s\nSubject: %s\nVersión de referencia: %s\n", req.Cluster, req.Subject, version)
	if res.Compatible {
		b.WriteString("Resultado: COMPATIBLE\n")
	} else {
		b.WriteString("Resultado: NO COMPATIBLE\n")
		if len(res.Messages) == 0 {
			b.WriteString("El registry no informó los motivos.\n")
		}
		for _, m := range res.Messages {
			fmt.Fprintf(&b, "- %s\n", m)
		}
	}
	b.WriteString("El esquema candidato no fue registrado.\n")
	return textResponse(b.String()), nil
}

// GetCompatibilityConfig devuelve el nivel de compatibilidad global y el del subject.
func (k *KafkaHandler) GetCompatibilityConfig(ctx context.Context, req GetCompatibilityConfigRequest) (*mcp_golang.ToolResponse, error) {
	start := time.Now()
	r, err := k.Pool.Registry(req.Cluster)
	if err != nil {
		return nil, err
	}
	global, err := r.Config(ctx, "")
	var subj *struct {
		level string
		found bool
	}
	if err == nil && req.Subject != "" {
		c, serr := r.Config(ctx, req.Subject)
		if serr != nil {
			err = serr
		} else {
			subj = &struct {
				level string
				found bool
			}{c.Level, c.Found}
		}
	}
	k.logInvocation("get_compatibility_config", req.Cluster, "", start, err, "subject", req.Subject)
	if err != nil {
		return nil, err
	}
	var b strings.Builder
	fmt.Fprintf(&b, "Cluster: %s\nNivel global: %s\n", req.Cluster, global.Level)
	if subj != nil {
		if subj.found {
			fmt.Fprintf(&b, "Subject %s: nivel propio %s (es el que aplica)\n", req.Subject, subj.level)
		} else {
			fmt.Fprintf(&b, "Subject %s: sin nivel propio; aplica el global %s\n", req.Subject, global.Level)
		}
	}
	return textResponse(b.String()), nil
}
