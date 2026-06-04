package chaincfg

import (
	"encoding/json"
	"testing"

	"github.com/stretchr/testify/require"

	"github.com/zircuit-labs/zkr-monorepo/op-node/rollup"
)

// TestGarfieldMonoFeeActivation locks in the gas-limit / prevRandao fork timing of the built-in
// chains against canonical history (verified against the live RPCs).
//
// The "Garfield" upgrade is split in two: op-node's prevrandao_disabling zeroes PrevRandao, while
// MonoFee caps the L2 gas limit to 10M (and must match l2-geth's params.MonoFeeBlock). On Garfield
// testnet (48898, genesis 1740336480, 2s blocks) canonical zeroes PrevRandao at block 3 (ts
// 1740336486) but only caps the gas limit at block 4 (ts 1740336488). If the two coincided, a
// from-genesis derivation would force 10M at block 3 and diverge from canonical's 30M.
func TestGarfieldMonoFeeActivation(t *testing.T) {
	const (
		tnBlock2 = uint64(1740336484)
		tnBlock3 = uint64(1740336486)
		tnBlock4 = uint64(1740336488)
	)

	require.NotNil(t, Testnet.PrevRandaoDisablingTime)
	require.NotNil(t, Testnet.MonoFeeTime)

	// block 2: before either fork.
	require.False(t, Testnet.IsPrevRandaoDisabling(tnBlock2), "block 2 must not zero prevRandao")
	require.False(t, Testnet.IsMonoFee(tnBlock2), "block 2 must keep the 30M gas limit")

	// block 3: prevRandao zeroed, gas limit still 30M (MonoFee NOT yet active) — the crux.
	require.True(t, Testnet.IsPrevRandaoDisabling(tnBlock3), "block 3 zeroes prevRandao")
	require.False(t, Testnet.IsMonoFee(tnBlock3), "block 3 must still be 30M (matches canonical)")

	// block 4: gas limit capped to 10M (MonoFee), prevRandao still zeroed.
	require.True(t, Testnet.IsPrevRandaoDisabling(tnBlock4), "block 4 keeps prevRandao zeroed")
	require.True(t, Testnet.IsMonoFee(tnBlock4), "block 4 caps the gas limit to 10M")

	// The decoupling is the whole point: on testnet the two forks must land on different blocks.
	require.NotEqual(t, *Testnet.PrevRandaoDisablingTime, *Testnet.MonoFeeTime,
		"Garfield testnet prevRandao-disabling and MonoFee must activate at different times")

	// Mainnet (48900): the two coincide, so behaviour is unchanged from before the split.
	require.NotNil(t, Mainnet.PrevRandaoDisablingTime)
	require.NotNil(t, Mainnet.MonoFeeTime)
	require.Equal(t, *Mainnet.PrevRandaoDisablingTime, *Mainnet.MonoFeeTime,
		"on mainnet prevRandao-disabling and MonoFee coincide")

	mnFork := *Mainnet.MonoFeeTime
	require.False(t, Mainnet.IsMonoFee(mnFork-1))
	require.True(t, Mainnet.IsMonoFee(mnFork))
}

// TestGarfieldMonoFeeRollupJSONRoundTrip guards the path external operators actually use: a
// rollup.json fed to op-node via --rollup.config. monofee_time must survive (de)serialization and
// keep decoupling from prevrandao_disabling_time, so a config-file node matches the built-in one.
// (A missing monofee_time would silently never cap the gas limit and diverge at block 4 instead.)
func TestGarfieldMonoFeeRollupJSONRoundTrip(t *testing.T) {
	data, err := json.Marshal(Testnet)
	require.NoError(t, err)
	require.Contains(t, string(data), `"prevrandao_disabling_time":1740336485`)
	require.Contains(t, string(data), `"monofee_time":1740336488`)

	var got rollup.Config
	require.NoError(t, json.Unmarshal(data, &got))
	require.NotNil(t, got.MonoFeeTime)
	require.Equal(t, uint64(1740336488), *got.MonoFeeTime)

	// Through the rollup.json path: block 3 still 30M, block 4 capped to 10M.
	require.True(t, got.IsPrevRandaoDisabling(1740336486))
	require.False(t, got.IsMonoFee(1740336486))
	require.True(t, got.IsMonoFee(1740336488))
}
