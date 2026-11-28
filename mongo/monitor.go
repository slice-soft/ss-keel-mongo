package mongo

import (
	"context"
	"sync"
	"time"

	"github.com/slice-soft/ss-keel-core/contracts"
	"go.mongodb.org/mongo-driver/event"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	"go.opentelemetry.io/otel/trace"
)

const tracerName = "github.com/slice-soft/ss-keel-mongo"

// untracedCommands are connection housekeeping, not application queries.
var untracedCommands = map[string]bool{
	"hello": true, "isMaster": true, "ismaster": true, "ping": true, "buildInfo": true,
	"saslStart": true, "saslContinue": true, "authenticate": true, "endSessions": true,
	"getnonce": true, "getLastError": true,
}

// mongoMonitor feeds DevPanel events and, unless tracing is off, emits an
// OpenTelemetry client span per command. The driver accepts one command
// monitor per client, so both live here.
type mongoMonitor struct {
	starts  sync.Map // int64 requestID -> time.Time
	spans   sync.Map // int64 requestID -> trace.Span
	emit    func(contracts.PanelEvent)
	tracing bool
}

func newMongoMonitor(emit func(contracts.PanelEvent), tracing bool) *mongoMonitor {
	return &mongoMonitor{emit: emit, tracing: tracing}
}

func (m *mongoMonitor) asCommandMonitor() *event.CommandMonitor {
	return &event.CommandMonitor{
		Started:   m.started,
		Succeeded: m.succeeded,
		Failed:    m.failed,
	}
}

func (m *mongoMonitor) started(ctx context.Context, e *event.CommandStartedEvent) {
	m.starts.Store(e.RequestID, time.Now())
	if !m.tracing || untracedCommands[e.CommandName] {
		return
	}
	if ctx == nil {
		ctx = context.Background()
	}

	// Span name "<command> <collection>"; the command document is never
	// recorded, because filters and documents carry user data.
	name := e.CommandName
	attrs := []attribute.KeyValue{
		attribute.String("db.system", "mongodb"),
		attribute.String("db.operation.name", e.CommandName),
	}
	if e.DatabaseName != "" {
		attrs = append(attrs, attribute.String("db.namespace", e.DatabaseName))
	}
	if collection, ok := e.Command.Lookup(e.CommandName).StringValueOK(); ok && collection != "" {
		name += " " + collection
		attrs = append(attrs, attribute.String("db.collection.name", collection))
	}
	_, span := otel.Tracer(tracerName).Start(ctx, name,
		trace.WithSpanKind(trace.SpanKindClient),
		trace.WithAttributes(attrs...),
	)
	m.spans.Store(e.RequestID, span)
}

func (m *mongoMonitor) endSpan(requestID int64, failure string) {
	value, ok := m.spans.LoadAndDelete(requestID)
	if !ok {
		return
	}
	span := value.(trace.Span)
	if failure != "" {
		span.SetStatus(codes.Error, failure)
	}
	span.End()
}

func (m *mongoMonitor) succeeded(_ context.Context, e *event.CommandSucceededEvent) {
	m.endSpan(e.RequestID, "")
	startVal, ok := m.starts.LoadAndDelete(e.RequestID)
	var durationMs int64
	if ok {
		durationMs = time.Since(startVal.(time.Time)).Milliseconds()
	}
	m.emit(contracts.PanelEvent{
		Timestamp: time.Now(),
		AddonID:   "mongo",
		Label:     e.CommandName,
		Level:     "info",
		Detail: map[string]any{
			"command":     e.CommandName,
			"duration_ms": durationMs,
		},
	})
}

func (m *mongoMonitor) failed(_ context.Context, e *event.CommandFailedEvent) {
	m.endSpan(e.RequestID, e.Failure)
	m.starts.LoadAndDelete(e.RequestID)
	m.emit(contracts.PanelEvent{
		Timestamp: time.Now(),
		AddonID:   "mongo",
		Label:     e.CommandName,
		Level:     "error",
		Detail: map[string]any{
			"command": e.CommandName,
			"failure": e.Failure,
		},
	})
}
