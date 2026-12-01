package kafka

import (
	"context"
	"encoding/binary"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"strings"
	"sync"
	"time"
	"unicode/utf8"

	"github.com/hamba/avro/v2"
	"go.uber.org/zap"
)

const (
	maxSchemaResponseBytes = 1 << 20
	registryHTTPTimeout    = 10 * time.Second
)

// SchemaResolver obtiene el schema Avro de un registry a partir de su id.
type SchemaResolver interface {
	Resolve(ctx context.Context, id int32) (avro.Schema, error)
}

// ErrSchemaNotFound indica que el registry no conoce el id pedido.
var ErrSchemaNotFound = errors.New("schema no encontrado en el registry")

// HTTPSchemaResolver consulta la API compatible con Confluent de Apicurio Registry
// (GET {base}/schemas/ids/{id}) sin credenciales y cachea por id durante la vida del proceso.
type HTTPSchemaResolver struct {
	base   string
	client *http.Client

	mu    sync.Mutex
	cache map[int32]*schemaEntry
}

type schemaEntry struct {
	once   sync.Once
	schema avro.Schema
	err    error
}

// NewHTTPSchemaResolver crea un resolver; baseURL incluye la ruta ccompat (ej. http://host:8081/apis/ccompat/v7).
func NewHTTPSchemaResolver(baseURL string) *HTTPSchemaResolver {
	return &HTTPSchemaResolver{
		base:   strings.TrimRight(baseURL, "/"),
		client: &http.Client{Timeout: registryHTTPTimeout},
		cache:  map[int32]*schemaEntry{},
	}
}

// Resolve devuelve el schema del id; consultas concurrentes del mismo id comparten una sola petición.
func (r *HTTPSchemaResolver) Resolve(ctx context.Context, id int32) (avro.Schema, error) {
	r.mu.Lock()
	e, ok := r.cache[id]
	if !ok {
		e = &schemaEntry{}
		r.cache[id] = e
	}
	r.mu.Unlock()

	e.once.Do(func() { e.schema, e.err = r.fetch(ctx, id) })
	// Los fallos de red no se cachean para permitir reintentos; el schema desconocido sí es estable.
	if e.err != nil && !errors.Is(e.err, ErrSchemaNotFound) {
		r.mu.Lock()
		if r.cache[id] == e {
			delete(r.cache, id)
		}
		r.mu.Unlock()
	}
	return e.schema, e.err
}

func (r *HTTPSchemaResolver) fetch(ctx context.Context, id int32) (avro.Schema, error) {
	req, err := http.NewRequestWithContext(ctx, http.MethodGet, fmt.Sprintf("%s/schemas/ids/%d", r.base, id), nil)
	if err != nil {
		return nil, err
	}
	resp, err := r.client.Do(req)
	if err != nil {
		return nil, fmt.Errorf("registry inaccesible: %w", err)
	}
	defer resp.Body.Close()
	if resp.StatusCode == http.StatusNotFound {
		return nil, fmt.Errorf("%w (id %d)", ErrSchemaNotFound, id)
	}
	if resp.StatusCode != http.StatusOK {
		return nil, fmt.Errorf("el registry respondió %d para el schema %d", resp.StatusCode, id)
	}
	body, err := io.ReadAll(io.LimitReader(resp.Body, maxSchemaResponseBytes+1))
	if err != nil {
		return nil, fmt.Errorf("error leyendo la respuesta del registry: %w", err)
	}
	if len(body) > maxSchemaResponseBytes {
		return nil, errors.New("la respuesta del registry excede el tamaño máximo permitido")
	}
	var payload struct {
		Schema string `json:"schema"`
	}
	if err := json.Unmarshal(body, &payload); err != nil || payload.Schema == "" {
		return nil, fmt.Errorf("respuesta inválida del registry para el schema %d", id)
	}
	schema, err := avro.Parse(payload.Schema)
	if err != nil {
		return nil, fmt.Errorf("schema %d inválido: %w", id, err)
	}
	return schema, nil
}

// Value formats devueltos por Decode.
const (
	FormatNull = "null"
	FormatText = "text"
	FormatAvro = "avro"
)

// DecodedValue es el value de un mensaje, interpretado según su formato.
type DecodedValue struct {
	Format   string
	SchemaID int32 // solo cuando Format == avro o el value tiene formato Confluent
	Text     string
	// DecodeError se informa cuando el value es Avro pero no pudo decodificarse; Text queda vacío.
	DecodeError string
	Warning     string
}

// Decoder interpreta values de mensajes. Resolver puede ser nil (registry no configurado).
type Decoder struct {
	Resolver SchemaResolver
	Logger   *zap.SugaredLogger
}

// Decode interpreta un value. Nunca falla: los errores se informan dentro del resultado.
func (d *Decoder) Decode(ctx context.Context, value []byte) DecodedValue {
	if len(value) == 0 {
		return DecodedValue{Format: FormatNull}
	}
	if value[0] != 0x00 || len(value) < 5 {
		return DecodedValue{Format: FormatText, Text: toText(value)}
	}
	id := int32(binary.BigEndian.Uint32(value[1:5]))
	if d.Resolver == nil {
		return DecodedValue{
			Format: FormatText, SchemaID: id, Text: toText(value),
			Warning: "value con formato Confluent sin decodificar: no hay --schema-registry-url configurado",
		}
	}
	out := DecodedValue{Format: FormatAvro, SchemaID: id}
	schema, err := d.Resolver.Resolve(ctx, id)
	if err != nil {
		return d.failed(out, id, err)
	}
	var v any
	if err := avro.Unmarshal(schema, value[5:], &v); err != nil {
		return d.failed(out, id, fmt.Errorf("error decodificando Avro: %w", err))
	}
	js, err := json.Marshal(normalizeAvro(v))
	if err != nil {
		return d.failed(out, id, err)
	}
	out.Text = string(js)
	return out
}

func (d *Decoder) failed(out DecodedValue, id int32, err error) DecodedValue {
	if d.Logger != nil {
		d.Logger.Warnw("schema.decode_failed", "schema_id", id, "error", err.Error())
	}
	out.DecodeError = fmt.Sprintf("schema %d: %v", id, err)
	return out
}

func toText(b []byte) string {
	if utf8.Valid(b) {
		return string(b)
	}
	return strings.ToValidUTF8(string(b), "\uFFFD")
}

// normalizeAvro convierte tipos que encoding/json no serializa (map[any]any, []byte).
func normalizeAvro(v any) any {
	switch t := v.(type) {
	case map[string]any:
		for k, x := range t {
			t[k] = normalizeAvro(x)
		}
		return t
	case map[any]any:
		m := make(map[string]any, len(t))
		for k, x := range t {
			m[fmt.Sprint(k)] = normalizeAvro(x)
		}
		return m
	case []any:
		for i, x := range t {
			t[i] = normalizeAvro(x)
		}
		return t
	case []byte:
		return string(t)
	default:
		return v
	}
}
