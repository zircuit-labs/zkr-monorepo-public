package derive

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/zircuit-labs/l2-geth/common"
	"github.com/zircuit-labs/zkr-monorepo/op-service/predeploys"
)

func TestTenrecSourcesMatchSpec(t *testing.T) {
	for _, test := range []struct {
		source       UpgradeDepositSource
		expectedHash string
	}{
		{
			source:       blockHashDeployerSource,
			expectedHash: "0x1ba9fb24f2a5595329a1e5d41aa133b0637e2d973e950d662f8e7c83dfb5e716",
		},
		{
			source:       deployL2toL1MessagePasserSource,
			expectedHash: "0x33739ade58bff907ebea78123242c6b7dcaebad369cd711571019a978f06062d",
		},
		{
			source:       updateL2toL1MessagePasserSource,
			expectedHash: "0xb210b99e2acb7561cc0207855fe02817f001e95f131047fc00c3ac6fb343e1c3",
		},
	} {
		require.Equal(t, common.HexToHash(test.expectedHash), test.source.SourceHash())
	}
}

func TestIsTenrecNetworkTransactions(t *testing.T) {
	upgradeTxns, err := TenrecNetworkUpgradeTransactions()
	require.NoError(t, err)
	require.Len(t, upgradeTxns, 3)

	deployBlockHashesSender, deployBlockHashesContract := toDepositTxn(t, upgradeTxns[0])
	require.Equal(t, deployBlockHashesSender, predeploys.EIP2935ContractDeployer)
	require.Equal(t, blockHashDeployerSource.SourceHash(), deployBlockHashesContract.SourceHash())
	require.Nil(t, deployBlockHashesContract.To())
	require.Equal(t, uint64(250_000), deployBlockHashesContract.Gas())
	require.Equal(t, blockHashDeploymentBytecode, deployBlockHashesContract.Data())

	deployL2toL1MessagePasser, deployL2toL1MessagePasserContract := toDepositTxn(t, upgradeTxns[1])
	require.Equal(t, deployL2toL1MessagePasser, common.HexToAddress("0x4210000000000000000000000000000000000006"))
	require.Equal(t, deployL2toL1MessagePasserSource.SourceHash(), deployL2toL1MessagePasserContract.SourceHash())
	require.Nil(t, deployL2toL1MessagePasserContract.To())
	require.Equal(t, uint64(2_000_000), deployL2toL1MessagePasserContract.Gas())
	require.Equal(t, L2toL1MessagePasserDeploymentBytecode, deployL2toL1MessagePasserContract.Data())

	updateL2toL1MessagePasserSender, updateL2toL1MessagePasser := toDepositTxn(t, upgradeTxns[2])
	require.Equal(t, updateL2toL1MessagePasserSender, common.Address{})
	require.Equal(t, updateL2toL1MessagePasserSource.SourceHash(), updateL2toL1MessagePasser.SourceHash())
	require.NotNil(t, updateL2toL1MessagePasser.To())
	require.Equal(t, *updateL2toL1MessagePasser.To(), common.HexToAddress("0x4200000000000000000000000000000000000016"))
	require.Equal(t, uint64(2_000_000), updateL2toL1MessagePasser.Gas())
	require.Equal(t, common.FromHex("0x4f1ef2860000000000000000000000003ba4007f5c922fbb33c454b41ea7a1f11e83df2c000000000000000000000000000000000000000000000000000000000000004000000000000000000000000000000000000000000000000000000000000000048129fc1c00000000000000000000000000000000000000000000000000000000"), updateL2toL1MessagePasser.Data())
}
