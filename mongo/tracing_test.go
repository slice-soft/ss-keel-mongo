package mongo

import (
	"context"
	"errors"
	"testing"

	"go.mongodb.org/mongo-driver/bson"
	"go.mongodb.org/mongo-driver/event"
	"go.opentelemetry.io/otel"
	"go.opentelemetry.io/otel/attribute"
	"go.opentelemetry.io/otel/codes"
	sdktrace "go.opentelemetry.io/otel/sdk/trace"
	"go.opentelemetry.io/otel/sdk/trace/tracetest"
	"go.opentelemetry.io/otel/trace"

	"github.com/slice-soft/ss-keel-core/contracts"
)

func useInMemoryTracer(t *testing.T) *tracetest.InMemoryExporter {
	t.Helper()
	spans := tracetest.NewInMemoryExporter()
	tp := sdktrace.NewTracerProvider(sdktrace.WithSyncer(spans))
	previous := otel.GetTracerProvider()
	otel.SetTracerProvider(tp)
	t.Cleanup(func() {
		otel.SetTracerProvider(previous)
		_ = tp.Shutdown(context.Background())
	})
	return spans
}

func command(t *testing.T, doc bson.D) bson.Raw {
	t.Helper()
	raw, err := bson.Marshal(doc)
	if err != nil {
		t.Fatal(err)
	}
	return raw
}

func attrs(kvs []attribute.KeyValue) map[attribute.Key]string {
	m := map[attribute.Key]string{}
	for _, kv := range kvs {
		m[kv.Key] = kv.Value.Emit()
	}
	return m
}

func TestMonitor_CommandBecomesChildSpan(t *testing.T) {
	spans := useInMemoryTracer(t)
	m := newMongoMonitor(func(contracts.PanelEvent) {}, true)

	ctx, parent := otel.Tracer("test").Start(context.Background(), "GET /posts")
	m.started(ctx, &event.CommandStartedEvent{
		CommandName: "find", DatabaseName: "shop", RequestID: 7,
		Command: command(t, bson.D{{Key: "find", Value: "posts"}, {Key: "filter", Value: bson.D{{Key: "email", Value: "secret@example.com"}}}}),
	})
	m.succeeded(ctx, &event.CommandSucceededEvent{CommandFinishedEvent: event.CommandFinishedEvent{CommandName: "find", RequestID: 7}})
	parent.End()

	got := spans.GetSpans()
	if len(got) != 2 {
		t.Fatalf("expected command + parent spans, got %d", len(got))
	}
	s := got[0]
	if s.Name != "find posts" {
		t.Errorf("name = %q, want \"find posts\"", s.Name)
	}
	if s.SpanKind != trace.SpanKindClient {
		t.Errorf("kind = %v, want client", s.SpanKind)
	}
	if s.Parent.SpanID() != parent.SpanContext().SpanID() {
		t.Error("command span is not a child of the request span")
	}
	a := attrs(s.Attributes)
	for k, want := range map[attribute.Key]string{
		"db.system": "mongodb", "db.namespace": "shop", "db.collection.name": "posts", "db.operation.name": "find",
	} {
		if a[k] != want {
			t.Errorf("%s = %q, want %q", k, a[k], want)
		}
	}
	for k, v := range a {
		if v == "secret@example.com" || k == "db.query.text" {
			t.Errorf("command values leaked in %s", k)
		}
	}
}

func TestMonitor_FailedCommandIsError(t *testing.T) {
	spans := useInMemoryTracer(t)
	m := newMongoMonitor(func(contracts.PanelEvent) {}, true)
	ctx := context.Background()
	m.started(ctx, &event.CommandStartedEvent{CommandName: "insert", DatabaseName: "shop", RequestID: 9, Command: command(t, bson.D{{Key: "insert", Value: "posts"}})})
	m.failed(ctx, &event.CommandFailedEvent{CommandFinishedEvent: event.CommandFinishedEvent{CommandName: "insert", RequestID: 9}, Failure: errors.New("E11000 duplicate key").Error()})

	got := spans.GetSpans()
	if len(got) != 1 || got[0].Status.Code != codes.Error {
		t.Fatalf("expected one Error span, got %+v", got)
	}
}

func TestMonitor_HandshakeCommandsAndDisabledTracingEmitNoSpans(t *testing.T) {
	spans := useInMemoryTracer(t)
	ctx := context.Background()

	m := newMongoMonitor(func(contracts.PanelEvent) {}, true)
	m.started(ctx, &event.CommandStartedEvent{CommandName: "ping", RequestID: 1, Command: command(t, bson.D{{Key: "ping", Value: 1}})})
	m.succeeded(ctx, &event.CommandSucceededEvent{CommandFinishedEvent: event.CommandFinishedEvent{CommandName: "ping", RequestID: 1}})

	off := newMongoMonitor(func(contracts.PanelEvent) {}, false)
	off.started(ctx, &event.CommandStartedEvent{CommandName: "find", RequestID: 2, Command: command(t, bson.D{{Key: "find", Value: "posts"}})})
	off.succeeded(ctx, &event.CommandSucceededEvent{CommandFinishedEvent: event.CommandFinishedEvent{CommandName: "find", RequestID: 2}})

	if n := len(spans.GetSpans()); n != 0 {
		t.Fatalf("expected no spans, got %d", n)
	}
}
