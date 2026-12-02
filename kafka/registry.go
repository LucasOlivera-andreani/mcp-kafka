package kafka

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"strings"

	"github.com/hamba/avro/v2"
)

const (
	registryContentType = "application/vnd.schemaregistry.v1+json"
	maxErrorDetailBytes = 500
)

// RegistryClient consulta en modo solo lectura la API ccompat de un Apicurio Registry.
// La única petición POST es la verificación de compatibilidad, que no registra nada.
type RegistryClient struct {
	cluster string
	base    string
	client  *http.Client
}

// SchemaInfo es una versión de un subject.
type SchemaInfo struct {
	Subject string
	Version int
	ID      int
	Schema  string
}

// SubjectVersion es una versión de un subject con su id de esquema.
type SubjectVersion struct {
	Version int
	ID      int
}

// CompatResult es el resultado de verificar un esquema candidato.
type CompatResult struct {
	Compatible bool
	Messages   []string
}

// CompatConfig es un nivel de compatibilidad; Found es false cuando el subject no tiene nivel propio.
type CompatConfig struct {
	Level string
	Found bool
}

// NewRegistryClient crea un cliente; baseURL incluye la ruta ccompat (ej. http://host:8081/apis/ccompat/v7).
func NewRegistryClient(cluster, baseURL string) *RegistryClient {
	return &RegistryClient{
		cluster: cluster,
		base:    strings.TrimRight(baseURL, "/"),
		client:  &http.Client{Timeout: registryHTTPTimeout},
	}
}

// ParseSchemaVersion valida una versión: entero positivo o "latest" (por defecto).
func ParseSchemaVersion(v string) (string, error) {
	v = strings.TrimSpace(v)
	if v == "" || strings.EqualFold(v, "latest") {
		return "latest", nil
	}
	n, err := strconv.Atoi(v)
	if err != nil || n < 1 {
		return "", fmt.Errorf("version inválida %q: debe ser un entero positivo o latest", v)
	}
	return strconv.Itoa(n), nil
}

// ValidateAvroSchema verifica que el texto sea JSON y un esquema Avro válido.
func ValidateAvroSchema(schema string) error {
	if !json.Valid([]byte(schema)) {
		return errors.New("el esquema candidato no es un JSON válido")
	}
	if _, err := avro.Parse(schema); err != nil {
		return fmt.Errorf("el esquema candidato no es un esquema Avro válido: %w", err)
	}
	return nil
}

type apiError struct {
	Code    int    `json:"error_code"`
	Message string `json:"message"`
}

type response struct {
	status int
	body   []byte
}

func (r *RegistryClient) do(ctx context.Context, method, path string, payload []byte) (*response, error) {
	var body io.Reader
	if payload != nil {
		body = bytes.NewReader(payload)
	}
	req, err := http.NewRequestWithContext(ctx, method, r.base+path, body)
	if err != nil {
		return nil, fmt.Errorf("registry del cluster %q: %w", r.cluster, err)
	}
	req.Header.Set("Accept", registryContentType+", application/json")
	if payload != nil {
		req.Header.Set("Content-Type", registryContentType)
	}
	resp, err := r.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("registry del cluster %q inaccesible: %w", r.cluster, err)
	}
	defer resp.Body.Close()
	data, err := io.ReadAll(io.LimitReader(resp.Body, maxSchemaResponseBytes+1))
	if err != nil {
		return nil, fmt.Errorf("error leyendo la respuesta del registry del cluster %q: %w", r.cluster, err)
	}
	if len(data) > maxSchemaResponseBytes {
		return nil, fmt.Errorf("la respuesta del registry del cluster %q excede el tamaño máximo permitido (%d bytes)", r.cluster, maxSchemaResponseBytes)
	}
	return &response{status: resp.StatusCode, body: data}, nil
}

func (r *RegistryClient) unexpected(resp *response) error {
	detail := strings.TrimSpace(string(resp.body))
	var ae apiError
	if json.Unmarshal(resp.body, &ae) == nil && ae.Message != "" {
		detail = ae.Message
	}
	if len(detail) > maxErrorDetailBytes {
		detail = detail[:maxErrorDetailBytes] + "…"
	}
	return fmt.Errorf("el registry del cluster %q respondió %d: %s", r.cluster, resp.status, detail)
}

func decodeJSON(r *RegistryClient, resp *response, out any) error {
	if err := json.Unmarshal(resp.body, out); err != nil {
		return fmt.Errorf("respuesta inválida del registry del cluster %q: %w", r.cluster, err)
	}
	return nil
}

// Subjects lista los subjects del registry.
func (r *RegistryClient) Subjects(ctx context.Context) ([]string, error) {
	resp, err := r.do(ctx, http.MethodGet, "/subjects", nil)
	if err != nil {
		return nil, err
	}
	if resp.status != http.StatusOK {
		return nil, r.unexpected(resp)
	}
	var out []string
	if err := decodeJSON(r, resp, &out); err != nil {
		return nil, err
	}
	return out, nil
}

// Versions devuelve las versiones de un subject con el id de cada una.
func (r *RegistryClient) Versions(ctx context.Context, subject string) ([]SubjectVersion, error) {
	resp, err := r.do(ctx, http.MethodGet, "/subjects/"+url.PathEscape(subject)+"/versions", nil)
	if err != nil {
		return nil, err
	}
	if resp.status == http.StatusNotFound {
		return nil, fmt.Errorf("el subject %q no existe en el registry del cluster %q", subject, r.cluster)
	}
	if resp.status != http.StatusOK {
		return nil, r.unexpected(resp)
	}
	var versions []int
	if err := decodeJSON(r, resp, &versions); err != nil {
		return nil, err
	}
	out := make([]SubjectVersion, 0, len(versions))
	for _, v := range versions {
		info, err := r.Schema(ctx, subject, strconv.Itoa(v))
		if err != nil {
			return nil, err
		}
		out = append(out, SubjectVersion{Version: v, ID: info.ID})
	}
	return out, nil
}

// Schema devuelve una versión de un subject ("latest" para la última).
func (r *RegistryClient) Schema(ctx context.Context, subject, version string) (*SchemaInfo, error) {
	version, err := ParseSchemaVersion(version)
	if err != nil {
		return nil, err
	}
	resp, err := r.do(ctx, http.MethodGet, "/subjects/"+url.PathEscape(subject)+"/versions/"+version, nil)
	if err != nil {
		return nil, err
	}
	if resp.status == http.StatusNotFound {
		return nil, r.notFoundVersion(resp, subject, version)
	}
	if resp.status != http.StatusOK {
		return nil, r.unexpected(resp)
	}
	var p struct {
		Subject    string `json:"subject"`
		Version    int    `json:"version"`
		ID         int    `json:"id"`
		Schema     string `json:"schema"`
		SchemaType string `json:"schemaType"`
	}
	if err := decodeJSON(r, resp, &p); err != nil {
		return nil, err
	}
	if err := r.requireAvro(p.SchemaType); err != nil {
		return nil, err
	}
	if p.Subject == "" {
		p.Subject = subject
	}
	return &SchemaInfo{Subject: p.Subject, Version: p.Version, ID: p.ID, Schema: p.Schema}, nil
}

func (r *RegistryClient) requireAvro(schemaType string) error {
	if schemaType == "" || strings.EqualFold(schemaType, "AVRO") {
		return nil
	}
	return fmt.Errorf("el registry del cluster %q devolvió un esquema %s: solo se soportan esquemas Avro", r.cluster, schemaType)
}

// notFoundVersion distingue subject inexistente (40401) de versión inexistente (40402) cuando el registry lo informa.
func (r *RegistryClient) notFoundVersion(resp *response, subject, version string) error {
	var ae apiError
	_ = json.Unmarshal(resp.body, &ae)
	switch {
	case ae.Code == 40401:
		return fmt.Errorf("el subject %q no existe en el registry del cluster %q", subject, r.cluster)
	case ae.Code == 40402 || version != "latest":
		return fmt.Errorf("la versión %s del subject %q no existe en el registry del cluster %q (o el subject no existe)", version, subject, r.cluster)
	default:
		return fmt.Errorf("el subject %q no existe en el registry del cluster %q", subject, r.cluster)
	}
}

// SchemaByID devuelve el esquema asociado a un id.
func (r *RegistryClient) SchemaByID(ctx context.Context, id int) (string, error) {
	if id < 1 {
		return "", fmt.Errorf("schema_id inválido %d: debe ser un entero positivo", id)
	}
	resp, err := r.do(ctx, http.MethodGet, "/schemas/ids/"+strconv.Itoa(id), nil)
	if err != nil {
		return "", err
	}
	if resp.status == http.StatusNotFound {
		return "", fmt.Errorf("el schema_id %d no existe en el registry del cluster %q; una causa frecuente es consultar el cluster equivocado", id, r.cluster)
	}
	if resp.status != http.StatusOK {
		return "", r.unexpected(resp)
	}
	var p struct {
		Schema     string `json:"schema"`
		SchemaType string `json:"schemaType"`
	}
	if err := decodeJSON(r, resp, &p); err != nil {
		return "", err
	}
	if err := r.requireAvro(p.SchemaType); err != nil {
		return "", err
	}
	return p.Schema, nil
}

// CheckCompatibility verifica un candidato contra una versión del subject sin registrarlo.
func (r *RegistryClient) CheckCompatibility(ctx context.Context, subject, version, candidate string) (*CompatResult, error) {
	version, err := ParseSchemaVersion(version)
	if err != nil {
		return nil, err
	}
	if err := ValidateAvroSchema(candidate); err != nil {
		return nil, err
	}
	// Apicurio responde 200 "compatible" aunque el subject no exista: se verifica antes (QA-01).
	if _, err := r.Schema(ctx, subject, version); err != nil {
		return nil, err
	}
	payload, err := json.Marshal(map[string]string{"schema": candidate})
	if err != nil {
		return nil, err
	}
	path := "/compatibility/subjects/" + url.PathEscape(subject) + "/versions/" + version + "?verbose=true"
	resp, err := r.do(ctx, http.MethodPost, path, payload)
	if err != nil {
		return nil, err
	}
	if resp.status == http.StatusNotFound {
		return nil, r.notFoundVersion(resp, subject, version)
	}
	if resp.status != http.StatusOK {
		return nil, r.unexpected(resp)
	}
	// El formato exacto varía entre versiones de Apicurio (DISC-01): se leen ambas variantes de nombre.
	var p map[string]any
	if err := decodeJSON(r, resp, &p); err != nil {
		return nil, err
	}
	res := &CompatResult{}
	found := false
	for _, k := range []string{"is_compatible", "isCompatible"} {
		if b, ok := p[k].(bool); ok {
			res.Compatible, found = b, true
		}
	}
	if !found {
		return nil, fmt.Errorf("respuesta de compatibilidad no reconocida del registry del cluster %q: %s", r.cluster, truncate(string(resp.body)))
	}
	if msgs, ok := p["messages"].([]any); ok {
		for _, m := range msgs {
			res.Messages = append(res.Messages, fmt.Sprint(m))
		}
	}
	return res, nil
}

// Config devuelve el nivel de compatibilidad global (subject vacío) o el propio de un subject.
func (r *RegistryClient) Config(ctx context.Context, subject string) (*CompatConfig, error) {
	path := "/config"
	if subject != "" {
		path += "/" + url.PathEscape(subject)
	}
	resp, err := r.do(ctx, http.MethodGet, path, nil)
	if err != nil {
		return nil, err
	}
	if resp.status == http.StatusNotFound && subject != "" {
		return &CompatConfig{}, nil
	}
	if resp.status != http.StatusOK {
		return nil, r.unexpected(resp)
	}
	var p map[string]any
	if err := decodeJSON(r, resp, &p); err != nil {
		return nil, err
	}
	for _, k := range []string{"compatibilityLevel", "compatibility"} {
		if s, ok := p[k].(string); ok && s != "" {
			return &CompatConfig{Level: s, Found: true}, nil
		}
	}
	return nil, fmt.Errorf("respuesta de configuración no reconocida del registry del cluster %q: %s", r.cluster, truncate(string(resp.body)))
}

func truncate(s string) string {
	if len(s) > maxErrorDetailBytes {
		return s[:maxErrorDetailBytes] + "…"
	}
	return s
}
