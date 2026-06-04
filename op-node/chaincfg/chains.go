package chaincfg

import (
	"fmt"
	"math/big"

	"github.com/zircuit-labs/l2-geth/common"
	"github.com/zircuit-labs/l2-geth/params"
	"github.com/zircuit-labs/zkr-monorepo/op-node/rollup"
	"github.com/zircuit-labs/zkr-monorepo/op-service/eth"
)

// mostly empty config for p2p tests
var P2PTestConfig *rollup.Config

func init() {
	P2PTestConfig = &rollup.Config{
		BlockTime: 2,
		L2ChainID: big.NewInt(901),
	}
}

var eip1559DenominatorCanyon uint64 = 250
var Mainnet = rollup.Config{
	Genesis: rollup.Genesis{
		L1: eth.BlockID{
			Hash:   common.HexToHash("0xc9be6608bc669ccda5ca8b35b959c50629e0cb3771546ab1684efd05a930821f"),
			Number: 20219898,
		},
		L2: eth.BlockID{
			Hash:   common.HexToHash("0x8500cf54183cec3749819985286df1ecfbd06999fe78ad19d3c3fbdbc34f07bd"),
			Number: 0,
		},
		L2Time: 1719936215,
		SystemConfig: eth.SystemConfig{
			BatcherAddr: common.HexToAddress("0xaf1e4f6a47af647f87c0ec814d8032c4a4bff145"),
			Overhead:    eth.Bytes32(common.HexToHash("0x0000000000000000000000000000000000000000000000000000000000000000")),
			Scalar:      eth.Bytes32(common.HexToHash("0x010000000000000000000000000000000000000000000000000c5fc500000558")),
			GasLimit:    30_000_000,
		},
	},
	BlockTime:                            2,
	MaxSequencerDrift:                    1800,
	SeqWindowSize:                        3600,
	ChannelTimeoutBedrock:                300,
	L1ChainID:                            big.NewInt(1),
	L2ChainID:                            big.NewInt(48900),
	RegolithTime:                         u64Ptr(0),
	CanyonTime:                           u64Ptr(0),
	DeltaTime:                            u64Ptr(0),
	EcotoneTime:                          u64Ptr(0),
	L2CancunTime:                         u64Ptr(1741726801),
	HyraxTime:                            u64Ptr(1741726801),
	PrevRandaoDisablingTime:              u64Ptr(1741726801),
	MonoFeeTime:                          u64Ptr(1741726801),
	IsthmusTime:                          u64Ptr(1747065600),
	TaurusTime:                           u64Ptr(1754402400),
	FjordTime:                            u64Ptr(1756130401),
	GraniteTime:                          u64Ptr(1756130401),
	HoloceneTime:                         u64Ptr(1756130401),
	TenrecTime:                           u64Ptr(1756130401),
	FuluTime:                             u64Ptr(1765202401),
	BatchInboxAddress:                    common.HexToAddress("0xff00000000000000000000000000000000048900"),
	DepositContractAddress:               common.HexToAddress("0x17bfafa932d2e23bd9b909fd5b4d2e2a27043fb1"),
	L1SystemConfigAddress:                common.HexToAddress("0x30f82a1ca89226e8b8815d6ebb728e3b18a428ff"),
	ProtocolVersionsAddress:              common.HexToAddress("0x0000000000000000000000000000000000000000"),
	CrisisControlRegistryContractAddress: common.HexToAddress("0x7d43EB137185aEa81A020563099e940Bb380F35e"),
	ChainOpConfig: &params.OptimismConfig{
		EIP1559Elasticity:        10,
		EIP1559Denominator:       50,
		EIP1559DenominatorCanyon: &eip1559DenominatorCanyon,
	},
}

var Testnet = rollup.Config{
	Genesis: rollup.Genesis{
		L1: eth.BlockID{
			Hash:   common.HexToHash("0xcfa6c5a091b5dfe9bfc72e72bb3fcfc34e159ec8f5ed1025843e79c59c8cb885"),
			Number: 7770587,
		},
		L2: eth.BlockID{
			Hash:   common.HexToHash("0x1fbd857dd0d57f7178d5ba64012307cf50003633b464eaca215b279b5994101c"),
			Number: 0,
		},
		L2Time: 1740336480,
		SystemConfig: eth.SystemConfig{
			BatcherAddr: common.HexToAddress("0xc8e400fe8594e3aa7332802f9c51109bcbd488c5"),
			Overhead:    eth.Bytes32(common.HexToHash("0x0000000000000000000000000000000000000000000000000000000000000834")),
			Scalar:      eth.Bytes32(common.HexToHash("0x00000000000000000000000000000000000000000000000000000000000f4240")),
			GasLimit:    30_000_000,
		},
	},
	BlockTime:                            2,
	MaxSequencerDrift:                    1800,
	SeqWindowSize:                        3600,
	ChannelTimeoutBedrock:                300,
	L1ChainID:                            big.NewInt(11155111),
	L2ChainID:                            big.NewInt(48898),
	RegolithTime:                         u64Ptr(0),
	CanyonTime:                           u64Ptr(0),
	DeltaTime:                            u64Ptr(0),
	EcotoneTime:                          u64Ptr(0),
	L2CancunTime:                         u64Ptr(0),
	HyraxTime:                            u64Ptr(0),
	PrevRandaoDisablingTime:              u64Ptr(1740336485),
	MonoFeeTime:                          u64Ptr(1740336488),
	IsthmusTime:                          u64Ptr(1746460800),
	TaurusTime:                           u64Ptr(1753797600),
	FjordTime:                            u64Ptr(1754920800),
	GraniteTime:                          u64Ptr(1754920800),
	HoloceneTime:                         u64Ptr(1754920800),
	TenrecTime:                           u64Ptr(1754920800),
	FuluTime:                             u64Ptr(1762869600),
	BatchInboxAddress:                    common.HexToAddress("0xff00000000000000000000000000000000048898"),
	DepositContractAddress:               common.HexToAddress("0x4e21a71ac3f7607da5c06153a17b1dd20e702c21"),
	L1SystemConfigAddress:                common.HexToAddress("0x3d3fc87ec70705ba6fddacc72d5c71440f64463f"),
	ProtocolVersionsAddress:              common.HexToAddress("0x0000000000000000000000000000000000000000"),
	CrisisControlRegistryContractAddress: common.HexToAddress("0xBEa946FF59F97Eec54e4B32a01e68d67fb4Df5A6"),
	PectraBlobScheduleTime:               u64Ptr(1744725600),
	ChainOpConfig: &params.OptimismConfig{
		EIP1559Elasticity:        10,
		EIP1559Denominator:       50,
		EIP1559DenominatorCanyon: &eip1559DenominatorCanyon,
	},
}

var NetworksByName = map[string]rollup.Config{
	"testnet": Testnet,
	"mainnet": Mainnet,
}

var L2ChainIDToNetworkDisplayName = func() map[string]string {
	out := make(map[string]string)
	for name, netCfg := range NetworksByName {
		out[fmt.Sprintf("%d", netCfg.L2ChainID)] = name
	}
	return out
}()

// AvailableNetworks returns the selection of network configurations that is available by default.
func AvailableNetworks() []string {
	networks := make([]string, 0, len(NetworksByName))
	for name := range NetworksByName {
		networks = append(networks, name)
	}
	return networks
}

func GetRollupConfig(name string) (*rollup.Config, error) {
	network, ok := NetworksByName[name]
	if !ok {
		return &rollup.Config{}, fmt.Errorf("invalid network %s", name)
	}

	return &network, nil
}

func u64Ptr(v uint64) *uint64 {
	return &v
}
