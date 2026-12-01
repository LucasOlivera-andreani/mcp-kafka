package kafka

import (
	"context"
	"errors"
	"fmt"
	"sort"
	"strings"
	"time"

	"github.com/twmb/franz-go/pkg/kadm"
	"github.com/twmb/franz-go/pkg/kgo"
)

const (
	// DefaultMaxResults y MaxResultsLimit acotan la cantidad de mensajes devueltos.
	DefaultMaxResults = 100
	MaxResultsLimit   = 1000
	// MaxValueBytes limita el tamaño del value devuelto por mensaje (el filtro se aplica sobre el value completo).
	MaxValueBytes = 8192

	defaultSearchTimeout = 30 * time.Second
	defaultWaitMax       = 60 * time.Second
)

// Message es un mensaje leído, con su value interpretado.
type Message struct {
	Topic          string            `json:"topic"`
	Partition      int32             `json:"partition"`
	Offset         int64             `json:"offset"`
	Timestamp      time.Time         `json:"timestamp"`
	Key            *string           `json:"key"`
	Headers        map[string]string `json:"headers,omitempty"`
	ValueFormat    string            `json:"value_format"`
	Value          *string           `json:"value"`
	ValueTruncated bool              `json:"value_truncated,omitempty"`
	SchemaID       *int32            `json:"schema_id,omitempty"`
	DecodeError    string            `json:"decode_error,omitempty"`
	Warning        string            `json:"warning,omitempty"`
}

// PartitionProgress describe hasta dónde se recorrió una partición.
type PartitionProgress struct {
	Partition  int32 `json:"partition"`
	StartOff   int64 `json:"start_offset"`
	EndOff     int64 `json:"end_offset"`
	LastOffset int64 `json:"last_offset"`
	Complete   bool  `json:"complete"`
}

// ReadResult es el resultado de leer o buscar mensajes.
type ReadResult struct {
	Messages   []Message           `json:"messages"`
	Count      int                 `json:"count"`
	NoResults  bool                `json:"no_results"`
	Truncated  bool                `json:"truncated"`
	Partitions []PartitionProgress `json:"partitions,omitempty"`
}

// SearchParams define una búsqueda. Key y Contains/NotContains se combinan con AND.
type SearchParams struct {
	Topic       string
	Key         *string
	Contains    string
	NotContains string
	Partitions  []int32 // vacío = todas
	StartOffset *int64  // vacío = inicio de cada partición
	MaxResults  int
	Timeout     time.Duration // 0 = valor por defecto del cliente
}

// WaitResult es el resultado de wait_for_message.
type WaitResult struct {
	Found            bool      `json:"found"`
	Messages         []Message `json:"messages"`
	EffectiveTimeout string    `json:"effective_timeout"`
	TimeoutCapped    bool      `json:"timeout_capped"`
}

type partitionRange struct{ start, end int64 }

// topicRanges valida el topic y devuelve el rango [start, end) de cada partición.
func (c *Client) topicRanges(ctx context.Context, topic string) (map[int32]partitionRange, error) {
	info, err := c.DescribeTopic(ctx, topic)
	if err != nil {
		return nil, err
	}
	cctx, cancel := c.opCtx(ctx)
	defer cancel()
	starts, err := c.admin.ListStartOffsets(cctx, topic)
	if err != nil {
		return nil, c.fail(err)
	}
	ends, err := c.admin.ListEndOffsets(cctx, topic)
	if err != nil {
		return nil, c.fail(err)
	}
	out := map[int32]partitionRange{}
	for _, p := range info.Partitions {
		s, okS := starts.Lookup(topic, p.ID)
		e, okE := ends.Lookup(topic, p.ID)
		if !okS || !okE {
			return nil, fmt.Errorf("no se pudieron obtener los offsets de la partición %d", p.ID)
		}
		if s.Err != nil {
			return nil, c.fail(s.Err)
		}
		if e.Err != nil {
			return nil, c.fail(e.Err)
		}
		out[p.ID] = partitionRange{start: s.Offset, end: e.Offset}
	}
	return out, nil
}

func sortedKeys(m map[int32]partitionRange) []int32 {
	ids := make([]int32, 0, len(m))
	for k := range m {
		ids = append(ids, k)
	}
	sort.Slice(ids, func(i, j int) bool { return ids[i] < ids[j] })
	return ids
}

func clampMax(n int) int {
	if n <= 0 {
		return DefaultMaxResults
	}
	if n > MaxResultsLimit {
		return MaxResultsLimit
	}
	return n
}

// ReadMessages lee mensajes de una partición desde un offset, sin grupo ni commit de offsets.
func (c *Client) ReadMessages(ctx context.Context, topic string, partition int32, offset int64, limit int) (*ReadResult, error) {
	limit = clampMax(limit)
	ranges, err := c.topicRanges(ctx, topic)
	if err != nil {
		return nil, err
	}
	r, ok := ranges[partition]
	if !ok {
		return nil, fmt.Errorf("la partición %d no existe en el topic %q (particiones válidas: %v)", partition, topic, sortedKeys(ranges))
	}
	if offset < r.start || offset > r.end {
		return nil, fmt.Errorf("offset %d fuera de rango en la partición %d: rango válido [%d, %d]", offset, partition, r.start, r.end)
	}
	res := &ReadResult{Messages: []Message{}}
	if offset == r.end {
		res.NoResults = true
		return res, nil
	}

	rctx, cancel := context.WithTimeout(ctx, c.searchTimeout)
	defer cancel()
	cl, err := c.newFastReader(map[string]map[int32]kgo.Offset{topic: {partition: kgo.NewOffset().At(offset)}})
	if err != nil {
		return nil, c.fail(err)
	}
	defer cl.Close()

	last := offset - 1
	for len(res.Messages) < limit && last+1 < r.end {
		fetches := cl.PollFetches(rctx)
		if rctx.Err() != nil {
			break
		}
		if err := firstFetchErr(fetches); err != nil {
			return nil, c.fail(err)
		}
		fetches.EachRecord(func(rec *kgo.Record) {
			if len(res.Messages) >= limit || rec.Offset >= r.end {
				return
			}
			res.Messages = append(res.Messages, c.toMessage(rctx, rec))
			last = rec.Offset
		})
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	res.Count = len(res.Messages)
	res.NoResults = res.Count == 0
	res.Truncated = last+1 < r.end
	res.Partitions = []PartitionProgress{{Partition: partition, StartOff: r.start, EndOff: r.end, LastOffset: last, Complete: !res.Truncated}}
	return res, nil
}

// SearchMessages recorre las particiones (todas o las indicadas) hasta el offset final capturado
// al comenzar, filtrando por key y contenido. Corta por tiempo límite o cantidad de resultados.
func (c *Client) SearchMessages(ctx context.Context, p SearchParams) (*ReadResult, error) {
	if p.Key == nil && p.Contains == "" && p.NotContains == "" {
		return nil, errors.New("indique al menos un filtro: key, contains o not_contains")
	}
	max := clampMax(p.MaxResults)
	timeout := p.Timeout
	if timeout <= 0 || timeout > c.searchTimeout {
		timeout = c.searchTimeout
	}

	ranges, err := c.topicRanges(ctx, p.Topic)
	if err != nil {
		return nil, err
	}
	selected, err := selectPartitions(ranges, p.Partitions, p.Topic)
	if err != nil {
		return nil, err
	}

	progress := map[int32]*PartitionProgress{}
	assign := map[int32]kgo.Offset{}
	pending := 0
	for _, id := range selected {
		r := ranges[id]
		from := r.start
		if p.StartOffset != nil && *p.StartOffset > from {
			from = *p.StartOffset
		}
		pp := &PartitionProgress{Partition: id, StartOff: r.start, EndOff: r.end, LastOffset: from - 1}
		pp.Complete = from >= r.end
		progress[id] = pp
		if !pp.Complete {
			assign[id] = kgo.NewOffset().At(from)
			pending++
		}
	}

	res := &ReadResult{Messages: []Message{}}
	began := time.Now()
	if pending > 0 {
		sctx, cancel := context.WithTimeout(ctx, timeout)
		defer cancel()
		cl, err := c.newFastReader(map[string]map[int32]kgo.Offset{p.Topic: assign})
		if err != nil {
			return nil, c.fail(err)
		}
		defer cl.Close()

		for pending > 0 && len(res.Messages) < max {
			fetches := cl.PollFetches(sctx)
			if sctx.Err() != nil {
				break
			}
			if err := firstFetchErr(fetches); err != nil {
				return nil, c.fail(err)
			}
			fetches.EachRecord(func(rec *kgo.Record) {
				pp := progress[rec.Partition]
				if pp == nil || pp.Complete || len(res.Messages) >= max {
					return
				}
				pp.LastOffset = rec.Offset
				if rec.Offset+1 >= pp.EndOff {
					pp.Complete = true
					pending--
				}
				if m, ok := c.matchRecord(sctx, rec, p.Key, p.Contains, p.NotContains); ok {
					res.Messages = append(res.Messages, m)
				}
			})
		}
		if err := ctx.Err(); err != nil {
			return nil, err
		}
	}

	for _, id := range selected {
		pp := progress[id]
		res.Partitions = append(res.Partitions, *pp)
		if !pp.Complete {
			res.Truncated = true
		}
		c.logger.Infow("search.partition_done", "topic", p.Topic, "partition", id,
			"start_offset", pp.StartOff, "end_offset", pp.EndOff, "last_offset", pp.LastOffset,
			"complete", pp.Complete, "duration_ms", time.Since(began).Milliseconds())
	}
	res.Count = len(res.Messages)
	res.NoResults = res.Count == 0
	return res, nil
}

func selectPartitions(ranges map[int32]partitionRange, wanted []int32, topic string) ([]int32, error) {
	if len(wanted) == 0 {
		return sortedKeys(ranges), nil
	}
	seen := map[int32]bool{}
	var out []int32
	for _, id := range wanted {
		if _, ok := ranges[id]; !ok {
			return nil, fmt.Errorf("la partición %d no existe en el topic %q (particiones válidas: %v)", id, topic, sortedKeys(ranges))
		}
		if !seen[id] {
			seen[id] = true
			out = append(out, id)
		}
	}
	sort.Slice(out, func(i, j int) bool { return out[i] < out[j] })
	return out, nil
}

// WaitForMessage espera mensajes con la key dada en todas las particiones, a partir de "ahora",
// de un offset (FromOffset) o de un timestamp (Since). El timeout se limita al máximo configurado.
func (c *Client) WaitForMessage(ctx context.Context, topic, key string, timeout time.Duration, fromOffset *int64, since *time.Time) (*WaitResult, error) {
	res := &WaitResult{Messages: []Message{}}
	if timeout <= 0 {
		timeout = c.waitMax
	}
	if timeout > c.waitMax {
		timeout = c.waitMax
		res.TimeoutCapped = true
	}
	res.EffectiveTimeout = timeout.String()

	ranges, err := c.topicRanges(ctx, topic)
	if err != nil {
		return nil, err
	}
	var sinceOffsets map[int32]int64
	if since != nil {
		cctx, cancel := c.opCtx(ctx)
		defer cancel()
		lo, err := c.admin.ListOffsetsAfterMilli(cctx, since.UnixMilli(), topic)
		if err != nil {
			return nil, c.fail(err)
		}
		sinceOffsets = map[int32]int64{}
		lo.Each(func(l kadm.ListedOffset) { sinceOffsets[l.Partition] = l.Offset })
	}

	assign := map[int32]kgo.Offset{}
	for id, r := range ranges {
		from := r.end
		switch {
		case fromOffset != nil:
			from = *fromOffset
			if from < r.start {
				from = r.start
			}
		case sinceOffsets != nil:
			if o, ok := sinceOffsets[id]; ok && o >= 0 {
				from = o
			}
		}
		assign[id] = kgo.NewOffset().At(from)
	}

	wctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()
	cl, err := c.newFastReader(map[string]map[int32]kgo.Offset{topic: assign})
	if err != nil {
		return nil, c.fail(err)
	}
	defer cl.Close()

	for len(res.Messages) == 0 {
		fetches := cl.PollFetches(wctx)
		if wctx.Err() != nil {
			break
		}
		if err := firstFetchErr(fetches); err != nil {
			return nil, c.fail(err)
		}
		fetches.EachRecord(func(rec *kgo.Record) {
			if m, ok := c.matchRecord(wctx, rec, &key, "", ""); ok {
				res.Messages = append(res.Messages, m)
			}
		})
	}
	if err := ctx.Err(); err != nil {
		return nil, err
	}
	res.Found = len(res.Messages) > 0
	return res, nil
}

// newFastReader crea un lector directo por partición (sin grupo) con buffers amplios para búsquedas rápidas.
func (c *Client) newFastReader(assign map[string]map[int32]kgo.Offset) (*kgo.Client, error) {
	return c.newReader(
		kgo.ConsumePartitions(assign),
		kgo.ConsumeResetOffset(kgo.NewOffset().AtStart()),
		kgo.FetchMaxBytes(50<<20),
		kgo.FetchMaxPartitionBytes(8<<20),
	)
}

func firstFetchErr(f kgo.Fetches) error {
	for _, e := range f.Errors() {
		if errors.Is(e.Err, context.Canceled) || errors.Is(e.Err, context.DeadlineExceeded) {
			continue
		}
		return fmt.Errorf("error leyendo %s[%d]: %w", e.Topic, e.Partition, e.Err)
	}
	return nil
}

func (c *Client) toMessage(ctx context.Context, rec *kgo.Record) Message {
	m, _ := c.buildMessage(ctx, rec)
	return m
}

// buildMessage arma el Message y devuelve además el texto interpretado completo (para filtrar).
func (c *Client) buildMessage(ctx context.Context, rec *kgo.Record) (Message, string) {
	dv := c.decoder.Decode(ctx, rec.Value)
	m := Message{
		Topic: rec.Topic, Partition: rec.Partition, Offset: rec.Offset, Timestamp: rec.Timestamp,
		ValueFormat: dv.Format, DecodeError: dv.DecodeError, Warning: dv.Warning,
	}
	if rec.Key != nil {
		k := toText(rec.Key)
		m.Key = &k
	}
	if len(rec.Headers) > 0 {
		m.Headers = make(map[string]string, len(rec.Headers))
		for _, h := range rec.Headers {
			m.Headers[h.Key] = toText(h.Value)
		}
	}
	if dv.SchemaID != 0 {
		id := dv.SchemaID
		m.SchemaID = &id
	}
	if dv.Format != FormatNull && dv.DecodeError == "" {
		text := dv.Text
		if len(text) > MaxValueBytes {
			text = strings.ToValidUTF8(text[:MaxValueBytes], "")
			m.ValueTruncated = true
		}
		m.Value = &text
	}
	return m, dv.Text
}

// matchRecord aplica los filtros; solo decodifica cuando hace falta evaluar el contenido.
func (c *Client) matchRecord(ctx context.Context, rec *kgo.Record, key *string, contains, notContains string) (Message, bool) {
	if key != nil && (rec.Key == nil || string(rec.Key) != *key) {
		return Message{}, false
	}
	m, full := c.buildMessage(ctx, rec)
	if !matchContent(m, full, contains, notContains) {
		return Message{}, false
	}
	return m, true
}

// matchContent evalúa contains/not_contains (sensible a mayúsculas) sobre el value interpretado.
// Los values nulos o no interpretables no cumplen ninguno de los dos filtros.
func matchContent(m Message, full, contains, notContains string) bool {
	if contains == "" && notContains == "" {
		return true
	}
	if m.ValueFormat == FormatNull || m.DecodeError != "" || m.Warning != "" {
		return false
	}
	if contains != "" && !strings.Contains(full, contains) {
		return false
	}
	if notContains != "" && strings.Contains(full, notContains) {
		return false
	}
	return true
}
