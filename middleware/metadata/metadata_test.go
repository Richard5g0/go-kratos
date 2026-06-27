package metadata

import (
	"context"
	"testing"

	"github.com/go-kratos/kratos/v2/metadata"
	"github.com/go-kratos/kratos/v2/transport"
)

type headerMock map[string][]string

func (h headerMock) Get(key string) string {
	if v, ok := h[key]; ok && len(v) > 0 {
		return v[0]
	}
	return ""
}

func (h headerMock) Set(key string, value string) {
	h[key] = []string{value}
}

func (h headerMock) Add(key string, value string) {
	h[key] = append(h[key], value)
}

func (h headerMock) Keys() []string {
	keys := make([]string, 0, len(h))
	for k := range h {
		keys = append(keys, k)
	}
	return keys
}

func (h headerMock) Values(key string) []string {
	return h[key]
}

type transportMock struct {
	kind      transport.Kind
	endpoint  string
	operation string
	reqHeader transport.Header
	resHeader transport.Header
}

func (tr *transportMock) Kind() transport.Kind {
	return tr.kind
}

func (tr *transportMock) Endpoint() string {
	return tr.endpoint
}

func (tr *transportMock) Operation() string {
	return tr.operation
}

func (tr *transportMock) RequestHeader() transport.Header {
	return tr.reqHeader
}

func (tr *transportMock) ReplyHeader() transport.Header {
	return tr.resHeader
}

func TestServer(t *testing.T) {
	tr := &transportMock{
		reqHeader: headerMock{
			"x-md-global-extra": []string{"extra-val"},
		},
	}
	ctx := transport.NewServerContext(context.Background(), tr)
	next := func(ctx context.Context, req interface{}) (interface{}, error) {
		if md, ok := metadata.FromServerContext(ctx); ok {
			if md.Get("x-md-global-extra") != "extra-val" {
				t.Errorf("expected extra-val, got %s", md.Get("x-md-global-extra"))
			}
		} else {
			t.Errorf("expected metadata to be present")
		}
		return req, nil
	}
	_, err := Server()(next)(ctx, "test")
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}

func TestClient(t *testing.T) {
	tr := &transportMock{
		reqHeader: headerMock{},
	}
	ctx := transport.NewClientContext(context.Background(), tr)
	ctx = metadata.NewClientContext(ctx, metadata.Metadata{"x-md-global-extra": "extra-val"})
	next := func(ctx context.Context, req interface{}) (interface{}, error) {
		return req, nil
	}
	_, err := Client()(next)(ctx, "test")
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
	if tr.reqHeader.Get("x-md-global-extra") != "extra-val" {
		t.Errorf("expected extra-val, got %s", tr.reqHeader.Get("x-md-global-extra"))
	}
}

func TestServerContextPropagation(t *testing.T) {
	tr := &transportMock{
		reqHeader: headerMock{
			"x-md-global-extra": []string{"extra-val"},
		},
	}
	ctx := transport.NewServerContext(context.Background(), tr)
	ctx = context.WithValue(ctx, "test-key", "test-val")
	next := func(ctx context.Context, req interface{}) (interface{}, error) {
		if val := ctx.Value("test-key"); val != "test-val" {
			t.Errorf("expected test-key to be test-val, got %v", val)
		}
		if md, ok := metadata.FromServerContext(ctx); ok {
			if md.Get("x-md-global-extra") != "extra-val" {
				t.Errorf("expected extra-val, got %s", md.Get("x-md-global-extra"))
			}
		} else {
			t.Errorf("expected metadata to be present")
		}
		return req, nil
	}
	_, err := Server()(next)(ctx, "test")
	if err != nil {
		t.Errorf("expected no error, got %v", err)
	}
}
