// Package catalog administra los clusters Kafka + Apicurio con nombre.
package catalog

import (
	"encoding/json"
	"errors"
	"fmt"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"strings"
	"sync"

	kafka "github.com/kanapuli/mcp-kafka/kafka"
	"go.uber.org/zap"
)

// Orígenes posibles de una entrada.
const (
	OriginDefault  = "default"
	OriginOverride = "override"
	OriginUser     = "usuario"
)

var namePattern = regexp.MustCompile(`^[a-z0-9][a-z0-9-]*$`)

// Cluster es una entrada del catálogo: un Kafka y su Apicurio. No contiene credenciales.
type Cluster struct {
	Name              string `json:"name"`
	BootstrapServers  string `json:"bootstrap_servers"`
	SchemaRegistryURL string `json:"schema_registry_url"`
	TLSCAFile         string `json:"tls_ca_file,omitempty"`
	Origin            string `json:"origin,omitempty"`
	Verified          bool   `json:"verified"`
}

// fileEntry es lo que se persiste: solo overrides y entradas de usuario.
type fileEntry struct {
	Name              string `json:"name"`
	BootstrapServers  string `json:"bootstrap_servers"`
	SchemaRegistryURL string `json:"schema_registry_url"`
	TLSCAFile         string `json:"tls_ca_file,omitempty"`
}

type fileContent struct {
	Clusters []fileEntry `json:"clusters"`
}

// Registry combina los defaults embebidos con el archivo de usuario.
type Registry struct {
	mu     sync.Mutex
	path   string
	logger *zap.SugaredLogger
}

// DefaultPath es la ruta del archivo de catálogo en el perfil del usuario.
func DefaultPath() (string, error) {
	dir, err := os.UserConfigDir()
	if err != nil {
		return "", fmt.Errorf("no se pudo ubicar el directorio de configuración: %w", err)
	}
	return filepath.Join(dir, "mcp-kafka", "clusters.json"), nil
}

// New crea un Registry sobre el archivo indicado (puede no existir).
func New(path string, logger *zap.SugaredLogger) *Registry {
	if logger == nil {
		logger = zap.NewNop().Sugar()
	}
	return &Registry{path: path, logger: logger}
}

// Path devuelve la ruta del archivo de catálogo.
func (r *Registry) Path() string { return r.path }

func (r *Registry) load() ([]fileEntry, error) {
	data, err := os.ReadFile(r.path)
	if errors.Is(err, os.ErrNotExist) {
		return nil, nil
	}
	if err != nil {
		r.logger.Errorw("catalog.load.error", "path", r.path, "error", err.Error())
		return nil, fmt.Errorf("no se pudo leer el catálogo \"%s\": %w", r.path, err)
	}
	var fc fileContent
	if err := json.Unmarshal(data, &fc); err != nil {
		r.logger.Errorw("catalog.load.error", "path", r.path, "error", err.Error())
		return nil, fmt.Errorf("el catálogo \"%s\" no es un JSON válido: %w", r.path, err)
	}
	return fc.Clusters, nil
}

func (r *Registry) save(entries []fileEntry) error {
	data, err := json.MarshalIndent(fileContent{Clusters: entries}, "", "  ")
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(r.path), 0o755); err != nil {
		return fmt.Errorf("no se pudo crear el directorio del catálogo: %w", err)
	}
	tmp := r.path + ".tmp"
	if err := os.WriteFile(tmp, data, 0o644); err != nil {
		return fmt.Errorf("no se pudo escribir el catálogo: %w", err)
	}
	if err := os.Rename(tmp, r.path); err != nil {
		_ = os.Remove(tmp)
		return fmt.Errorf("no se pudo guardar el catálogo: %w", err)
	}
	return nil
}

func isDefault(name string) bool {
	for _, d := range Defaults() {
		if d.Name == name {
			return true
		}
	}
	return false
}

func fromEntry(e fileEntry, origin string) Cluster {
	return Cluster{Name: e.Name, BootstrapServers: e.BootstrapServers, SchemaRegistryURL: e.SchemaRegistryURL, TLSCAFile: e.TLSCAFile, Origin: origin, Verified: true}
}

func merge(entries []fileEntry) []Cluster {
	byName := map[string]fileEntry{}
	for _, e := range entries {
		byName[e.Name] = e
	}
	var out []Cluster
	for _, d := range Defaults() {
		if e, ok := byName[d.Name]; ok {
			out = append(out, fromEntry(e, OriginOverride))
			delete(byName, d.Name)
			continue
		}
		out = append(out, d)
	}
	for _, e := range entries {
		if _, ok := byName[e.Name]; ok {
			out = append(out, fromEntry(e, OriginUser))
		}
	}
	return out
}

// List devuelve defaults, overrides y entradas de usuario.
func (r *Registry) List() ([]Cluster, error) {
	r.mu.Lock()
	defer r.mu.Unlock()
	entries, err := r.load()
	if err != nil {
		return nil, err
	}
	return merge(entries), nil
}

func names(cs []Cluster) string {
	n := make([]string, len(cs))
	for i, c := range cs {
		n[i] = c.Name
	}
	return strings.Join(n, ", ")
}

// Resolve devuelve el cluster por nombre con los errores exigidos por la spec.
func (r *Registry) Resolve(name string) (Cluster, error) {
	cs, err := r.List()
	if err != nil {
		return Cluster{}, err
	}
	if name == "" {
		return Cluster{}, fmt.Errorf("cluster es obligatorio; clusters disponibles: %s", names(cs))
	}
	for _, c := range cs {
		if c.Name == name {
			return c, nil
		}
	}
	return Cluster{}, fmt.Errorf("cluster %q no existe; clusters disponibles: %s", name, names(cs))
}

// Validate valida los datos de una entrada.
func Validate(c Cluster) error {
	if !namePattern.MatchString(c.Name) {
		return fmt.Errorf("nombre %q inválido: use minúsculas, números y guiones (^[a-z0-9][a-z0-9-]*$)", c.Name)
	}
	if _, _, err := kafka.ParseBrokers(strings.Split(c.BootstrapServers, ",")); err != nil {
		return fmt.Errorf("bootstrap_servers inválido: %w", err)
	}
	u, err := url.Parse(c.SchemaRegistryURL)
	if err != nil || (u.Scheme != "http" && u.Scheme != "https") || u.Host == "" {
		return fmt.Errorf("schema_registry_url %q inválida: debe ser una URL http o https", c.SchemaRegistryURL)
	}
	if c.TLSCAFile != "" {
		if st, err := os.Stat(c.TLSCAFile); err != nil || st.IsDir() {
			return fmt.Errorf("tls_ca_file %q no existe o no es un archivo", c.TLSCAFile)
		}
	}
	return nil
}

func toEntry(c Cluster) fileEntry {
	return fileEntry{Name: c.Name, BootstrapServers: c.BootstrapServers, SchemaRegistryURL: c.SchemaRegistryURL, TLSCAFile: c.TLSCAFile}
}

func (r *Registry) logChange(op, name string) {
	r.logger.Infow("catalog.changed", "op", op, "cluster", name)
}

// Add registra una entrada nueva.
func (r *Registry) Add(c Cluster) error {
	if err := Validate(c); err != nil {
		return err
	}
	r.mu.Lock()
	defer r.mu.Unlock()
	entries, err := r.load()
	if err != nil {
		return err
	}
	for _, existing := range merge(entries) {
		if existing.Name == c.Name {
			return fmt.Errorf("el cluster %q ya existe; use update_cluster", c.Name)
		}
	}
	if err := r.save(append(entries, toEntry(c))); err != nil {
		return err
	}
	r.logChange("add", c.Name)
	return nil
}

// Update modifica los campos informados de una entrada existente; un default queda como override.
func (r *Registry) Update(name, bootstrap, registry, caFile string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	entries, err := r.load()
	if err != nil {
		return err
	}
	var current *Cluster
	for _, c := range merge(entries) {
		if c.Name == name {
			cc := c
			current = &cc
		}
	}
	if current == nil {
		return fmt.Errorf("el cluster %q no existe; use add_cluster", name)
	}
	if bootstrap != "" {
		current.BootstrapServers = bootstrap
	}
	if registry != "" {
		current.SchemaRegistryURL = registry
	}
	if caFile != "" {
		current.TLSCAFile = caFile
	}
	if err := Validate(*current); err != nil {
		return err
	}
	replaced := false
	for i := range entries {
		if entries[i].Name == name {
			entries[i] = toEntry(*current)
			replaced = true
		}
	}
	if !replaced {
		entries = append(entries, toEntry(*current))
	}
	if err := r.save(entries); err != nil {
		return err
	}
	r.logChange("update", name)
	return nil
}

// Remove quita una entrada de usuario o restaura el default si era un override.
func (r *Registry) Remove(name string) error {
	r.mu.Lock()
	defer r.mu.Unlock()
	entries, err := r.load()
	if err != nil {
		return err
	}
	idx := -1
	for i, e := range entries {
		if e.Name == name {
			idx = i
		}
	}
	if idx < 0 {
		if isDefault(name) {
			return fmt.Errorf("%q es un cluster de la compañía y no se puede eliminar", name)
		}
		return fmt.Errorf("el cluster %q no existe", name)
	}
	if err := r.save(append(entries[:idx:idx], entries[idx+1:]...)); err != nil {
		return err
	}
	r.logChange("remove", name)
	return nil
}
