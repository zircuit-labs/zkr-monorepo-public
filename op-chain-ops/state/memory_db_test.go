package state_test

import (
	crand "crypto/rand"
	"math/big"
	"math/rand"
	"testing"
	"time"

	"github.com/holiman/uint256"
	"github.com/stretchr/testify/require"
	"github.com/zircuit-labs/l2-geth/common"
	"github.com/zircuit-labs/l2-geth/core/tracing"
	"github.com/zircuit-labs/l2-geth/crypto"

	"github.com/zircuit-labs/zkr-monorepo/op-chain-ops/state"
)

func TestAddBalance(t *testing.T) {
	t.Parallel()

	rng := rand.New(rand.NewSource(time.Now().UnixNano()))
	db := state.NewMemoryStateDB(nil)

	for range 100 {
		key, _ := crypto.GenerateKey()
		addr := crypto.PubkeyToAddress(key.PublicKey)
		value := uint256.NewInt(uint64(rng.Intn(1000)))

		db.CreateAccount(addr)
		db.AddBalance(addr, value, tracing.BalanceChangeUnspecified)

		account := db.GetAccount(addr)
		require.NotNil(t, account)
		require.Equal(t, uint256.MustFromBig(account.Balance), value)
	}
}

func TestCode(t *testing.T) {
	t.Parallel()

	db := state.NewMemoryStateDB(nil)

	for range 100 {
		key, _ := crypto.GenerateKey()
		addr := crypto.PubkeyToAddress(key.PublicKey)

		db.CreateAccount(addr)

		pre := db.GetCode(addr)
		require.Nil(t, pre)

		code := make([]byte, rand.Intn(1024))
		_, err := crand.Read(code)
		require.NoError(t, err)

		db.SetCode(addr, code)

		post := db.GetCode(addr)
		if len(code) == 0 {
			require.Nil(t, post)
		} else {
			require.Equal(t, post, code)
		}

		size := db.GetCodeSize(addr)
		require.Equal(t, size, len(code))

		codeHash := db.GetCodeHash(addr)
		require.Equal(t, codeHash, common.BytesToHash(crypto.Keccak256(code)))
	}
}

func BigEqual(a, b *big.Int) bool {
	if a == nil || b == nil {
		return a == b
	}
	return a.Cmp(b) == 0
}
