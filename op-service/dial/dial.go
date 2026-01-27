package dial

import (
	"context"
	"fmt"
	"time"

	"github.com/zircuit-labs/l2-geth/ethclient"
	"github.com/zircuit-labs/l2-geth/log"
	"github.com/zircuit-labs/l2-geth/rpc"
	"github.com/zircuit-labs/zkr-monorepo/op-service/client"
	"github.com/zircuit-labs/zkr-monorepo/op-service/retry"
	"github.com/zircuit-labs/zkr-monorepo/op-service/sources"
)

// dialConfig holds configuration for dialing RPC endpoints.
type dialConfig struct {
	userAgent string
}

// DialOption configures dialing behavior.
type DialOption func(*dialConfig)

// WithUserAgent sets the User-Agent header for HTTP RPC requests.
func WithUserAgent(userAgent string) DialOption {
	return func(cfg *dialConfig) {
		cfg.userAgent = userAgent
	}
}

// DefaultDialTimeout is a default timeout for dialing a client.
const (
	DefaultDialTimeout = 1 * time.Minute
	defaultRetryCount  = 30
	defaultRetryTime   = 2 * time.Second
)

// DialEthClientWithTimeout attempts to dial the L2 provider using the provided
// URL. If the dial doesn't complete within defaultDialTimeout seconds, this
// method will return an error.
func DialEthClientWithTimeout(ctx context.Context, timeout time.Duration, log log.Logger, url string, opts ...DialOption) (*ethclient.Client, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var cfg dialConfig
	for _, opt := range opts {
		opt(&cfg)
	}

	c, err := dialRPCClientWithBackoff(ctx, log, url, cfg.userAgent)
	if err != nil {
		return nil, err
	}

	return ethclient.NewClient(c), nil
}

// DialRollupClientWithTimeout attempts to dial the RPC provider using the provided URL.
// If the dial doesn't complete within timeout seconds, this method will return an error.
func DialRollupClientWithTimeout(ctx context.Context, timeout time.Duration, log log.Logger, url string, opts ...DialOption) (*sources.RollupClient, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var cfg dialConfig
	for _, opt := range opts {
		opt(&cfg)
	}

	rpcCl, err := dialRPCClientWithBackoff(ctx, log, url, cfg.userAgent)
	if err != nil {
		return nil, err
	}

	return sources.NewRollupClient(client.NewBaseRPCClient(rpcCl)), nil
}

// DialRPCClientWithTimeout attempts to dial the RPC provider using the provided URL.
// If the dial doesn't complete within timeout seconds, this method will return an error.
func DialRPCClientWithTimeout(ctx context.Context, timeout time.Duration, log log.Logger, url string, opts ...DialOption) (*rpc.Client, error) {
	ctx, cancel := context.WithTimeout(ctx, timeout)
	defer cancel()

	var cfg dialConfig
	for _, opt := range opts {
		opt(&cfg)
	}

	return dialRPCClientWithBackoff(ctx, log, url, cfg.userAgent)
}

// Dials a JSON-RPC endpoint repeatedly, with a backoff, until a client connection is established. Auth is optional.
func dialRPCClientWithBackoff(ctx context.Context, log log.Logger, addr string, userAgent string) (*rpc.Client, error) {
	bOff := retry.Fixed(defaultRetryTime)
	return retry.Do(ctx, defaultRetryCount, bOff, func() (*rpc.Client, error) {
		return dialRPCClient(ctx, log, addr, userAgent)
	})
}

// Dials a JSON-RPC endpoint once.
func dialRPCClient(ctx context.Context, log log.Logger, addr string, userAgent string) (*rpc.Client, error) {
	if !client.IsURLAvailable(ctx, addr) {
		log.Warn("failed to dial address, but may connect later", "addr", addr)
		return nil, fmt.Errorf("address unavailable (%s)", addr)
	}
	var opts []rpc.ClientOption
	if userAgent != "" {
		opts = append(opts, rpc.WithHTTPClient(client.NewHTTPClientWithUserAgent(userAgent)))
	}
	c, err := rpc.DialOptions(ctx, addr, opts...)
	if err != nil {
		return nil, fmt.Errorf("failed to dial address (%s): %w", addr, err)
	}
	return c, nil
}
