package rpc

import (
	"context"

	"github.com/zircuit-labs/l2-geth/common/hexutil"
	"github.com/zircuit-labs/l2-geth/ethclient"
	"github.com/zircuit-labs/l2-geth/log"
)

var ExecutionMinerRPCNamespace = "miner"

// ExecutionMinerProxyBackend implements an execution rpc proxy with a leadership check before each call.
type ExecutionMinerProxyBackend struct {
	log    log.Logger
	con    conductor
	client *ethclient.Client
}

var _ ExecutionMinerProxyAPI = (*ExecutionMinerProxyBackend)(nil)

func NewExecutionMinerProxyBackend(log log.Logger, con conductor, client *ethclient.Client) *ExecutionMinerProxyBackend {
	return &ExecutionMinerProxyBackend{
		log:    log,
		con:    con,
		client: client,
	}
}

func (api *ExecutionMinerProxyBackend) SetMaxDASize(ctx context.Context, maxTxSize, maxBlockSize hexutil.Big) bool {
	var result bool
	if !api.con.Leader(ctx) {
		return false
	}
	err := api.client.Client().Call(&result, "miner_setMaxDASize", maxTxSize, maxBlockSize)
	if err != nil {
		return false
	}
	return result
}
