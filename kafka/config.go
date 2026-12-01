package kafka

import (
	"crypto/tls"
	"crypto/x509"
	"errors"
	"fmt"
	"os"
	"strings"
)

// ParseBrokers separa las direcciones de los brokers y detecta si se pide TLS.
// El esquema ssl:// activa TLS; plaintext:// o sin esquema, no. No se admite mezclar esquemas.
func ParseBrokers(servers []string) (addrs []string, useTLS bool, err error) {
	if len(servers) == 0 {
		return nil, false, errors.New("bootstrap servers cannot be empty")
	}
	var tlsCount, plainCount int
	for _, s := range servers {
		s = strings.TrimSpace(s)
		if s == "" {
			continue
		}
		lower := strings.ToLower(s)
		switch {
		case strings.HasPrefix(lower, "ssl://"):
			tlsCount++
			s = s[len("ssl://"):]
		case strings.HasPrefix(lower, "plaintext://"):
			plainCount++
			s = s[len("plaintext://"):]
		case strings.Contains(s, "://"):
			return nil, false, fmt.Errorf("esquema no soportado en %q: use ssl:// o plaintext://", s)
		default:
			plainCount++
		}
		if s == "" {
			return nil, false, errors.New("bootstrap server sin host")
		}
		addrs = append(addrs, s)
	}
	if len(addrs) == 0 {
		return nil, false, errors.New("bootstrap servers cannot be empty")
	}
	if tlsCount > 0 && plainCount > 0 {
		return nil, false, errors.New("no se pueden mezclar brokers ssl:// con brokers sin TLS")
	}
	return addrs, tlsCount > 0, nil
}

// buildTLSConfig arma la configuración TLS verificando el certificado del servidor.
// Si se indica un CA, se suma al pool del sistema.
func buildTLSConfig(caFile string) (*tls.Config, error) {
	pool, err := x509.SystemCertPool()
	if err != nil || pool == nil {
		pool = x509.NewCertPool()
	}
	if caFile != "" {
		pem, err := os.ReadFile(caFile)
		if err != nil {
			return nil, fmt.Errorf("no se pudo leer el CA %q: %w", caFile, err)
		}
		if !pool.AppendCertsFromPEM(pem) {
			return nil, fmt.Errorf("el archivo %q no contiene certificados PEM válidos", caFile)
		}
	}
	return &tls.Config{MinVersion: tls.VersionTLS12, RootCAs: pool}, nil
}
