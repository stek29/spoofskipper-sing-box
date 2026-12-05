package adapter

import (
	"context"

	"github.com/sagernet/sing-box/log"
	"github.com/sagernet/sing-box/option"
)

type Endpoint interface {
	Lifecycle
	Type() string
	Tag() string
	Outbound
	IsEndpoint()
}

// ConstructedCloser is implemented by endpoints whose constructor already owns
// resources, such as a userspace network stack, that are otherwise released
// only by a cleanup registered at StartStateInitialize. A box calls it for every
// endpoint after its scope closes, so it must be idempotent and safe whether or
// not the endpoint was ever started.
type ConstructedCloser interface {
	CloseConstructed() error
}

type EndpointRegistry interface {
	option.EndpointOptionsRegistry
	Create(ctx context.Context, router Router, logger log.ContextLogger, tag string, endpointType string, options any) (Endpoint, error)
}

type EndpointManager interface {
	Lifecycle
	StartEndpoint(endpoint Endpoint) error
	Endpoints() []Endpoint
	Get(tag string) (Endpoint, bool)
	Create(ctx context.Context, router Router, logger log.ContextLogger, tag string, endpointType string, options any) error
}
