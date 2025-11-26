package derive

import (
	"testing"

	"github.com/stretchr/testify/require"
	"github.com/zircuit-labs/l2-geth/common"
	"github.com/zircuit-labs/zkr-monorepo/op-bindings/predeploys"
)

func TestTaurusSourcesMatchSpec(t *testing.T) {
	for _, test := range []struct {
		source       UpgradeDepositSource
		expectedHash string
	}{
		{
			source:       deployTaurusL2ControllerSource,
			expectedHash: "0xde147028816a782007b9906d2bbd4a08d3bcf6d381a8ddec1ade6efb08969afe",
		},
		{
			source:       updateTaurusL2ControllerProxySource,
			expectedHash: "0x1adf5bb82dfe18f4de083726aac4b00f2886fad616c1986e3efed291b97aa6a7",
		},
	} {
		require.Equal(t, common.HexToHash(test.expectedHash), test.source.SourceHash())
	}
}

func TestTaurusNetworkTransactions(t *testing.T) {
	upgradeTxns, err := TaurusNetworkUpgradeTransactions()
	require.NoError(t, err)
	require.Len(t, upgradeTxns, 2)

	deployL2ControllerSender, deployL2Controller := toDepositTxn(t, upgradeTxns[0])
	require.Equal(t, deployL2ControllerSender, common.HexToAddress("0x5210000000000000000000000000000000000000"))
	require.Equal(t, deployTaurusL2ControllerSource.SourceHash(), deployL2Controller.SourceHash())
	require.Nil(t, deployL2Controller.To())
	require.Equal(t, uint64(2_000_000), deployL2Controller.Gas())
	require.Equal(t, L2ControllerTaurusDeploymentBytecode, deployL2Controller.Data())

	updateL2ControllerProxySender, updateL2ControllerProxy := toDepositTxn(t, upgradeTxns[1])
	require.Equal(t, updateL2ControllerProxySender, predeploys.ProxyAdminAddr)
	require.Equal(t, updateTaurusL2ControllerProxySource.SourceHash(), updateL2ControllerProxy.SourceHash())
	require.NotNil(t, updateL2ControllerProxy.To())
	require.Equal(t, *updateL2ControllerProxy.To(), common.HexToAddress("0x4200000000000000000000000000000000000100"))
	require.Equal(t, uint64(50_000), updateL2ControllerProxy.Gas())
	require.Equal(t, common.FromHex("3659cfe60000000000000000000000002023b2063b78fAeaf29B7d55a857509bff5464D9"), updateL2ControllerProxy.Data())
}
