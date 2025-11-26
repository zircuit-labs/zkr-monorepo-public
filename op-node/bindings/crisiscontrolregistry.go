// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package bindings

import (
	"errors"
	"math/big"
	"strings"

	ethereum "github.com/ethereum/go-ethereum"
	"github.com/ethereum/go-ethereum/accounts/abi"
	"github.com/ethereum/go-ethereum/accounts/abi/bind"
	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/event"
)

// Reference imports to suppress errors if they are not otherwise used.
var (
	_ = errors.New
	_ = big.NewInt
	_ = strings.NewReader
	_ = ethereum.NotFound
	_ = bind.Bind
	_ = common.Big1
	_ = types.BloomLookup
	_ = event.NewSubscription
	_ = abi.ConvertType
)

// CrisisControlRegistryCrisisControlEntry is an auto generated low-level Go binding around an user-defined struct.
type CrisisControlRegistryCrisisControlEntry struct {
	BlockNumber          uint64
	L2StartNum           uint64
	L2EndNum             uint64
	L2StartHash          [32]byte
	L2EndHash            [32]byte
	TxHashL1BlockNumbers []uint64
}

// CrisisControlRegistryMetaData contains all meta data concerning the CrisisControlRegistry contract.
var CrisisControlRegistryMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"acceptOwnership\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"buildEntryAbort\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"buildEntryAdd\",\"inputs\":[{\"name\":\"txHashes\",\"type\":\"bytes32[]\",\"internalType\":\"bytes32[]\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"buildEntryBlocks\",\"inputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"\",\"type\":\"uint64\",\"internalType\":\"uint64\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"buildEntryLength\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"confirmEntry\",\"inputs\":[{\"name\":\"idxToFinalize\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"getEntry\",\"inputs\":[{\"name\":\"index\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[{\"name\":\"entry\",\"type\":\"tuple\",\"internalType\":\"structCrisisControlRegistry.CrisisControlEntry\",\"components\":[{\"name\":\"blockNumber\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"l2StartNum\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"l2EndNum\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"l2StartHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"l2EndHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"txHashL1BlockNumbers\",\"type\":\"uint64[]\",\"internalType\":\"uint64[]\"}]}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"initialize\",\"inputs\":[{\"name\":\"_owner\",\"type\":\"address\",\"internalType\":\"address\"},{\"name\":\"_l2OutputOracle\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"l2OutputOracle\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"contractL2OutputOracle\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"latestEntry\",\"inputs\":[],\"outputs\":[{\"name\":\"entry\",\"type\":\"tuple\",\"internalType\":\"structCrisisControlRegistry.CrisisControlEntry\",\"components\":[{\"name\":\"blockNumber\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"l2StartNum\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"l2EndNum\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"l2StartHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"l2EndHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"txHashL1BlockNumbers\",\"type\":\"uint64[]\",\"internalType\":\"uint64[]\"}]}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"numEntries\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"owner\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"pendingFinalization\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"bool\",\"internalType\":\"bool\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"pendingOwner\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"recordEntry\",\"inputs\":[{\"name\":\"l2StartNum\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"l2EndNum\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"l2StartHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"l2EndHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"numberOfEntries\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"removeEntry\",\"inputs\":[{\"name\":\"idxToRemove\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"renounceOwnership\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"transferOwnership\",\"inputs\":[{\"name\":\"newOwner\",\"type\":\"address\",\"internalType\":\"address\"}],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"function\",\"name\":\"version\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"stateMutability\":\"view\"},{\"type\":\"event\",\"name\":\"ConfirmedCrisisControl\",\"inputs\":[{\"name\":\"index\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Initialized\",\"inputs\":[{\"name\":\"version\",\"type\":\"uint64\",\"indexed\":false,\"internalType\":\"uint64\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"NewCrisisControl\",\"inputs\":[{\"name\":\"index\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"entry\",\"type\":\"tuple\",\"indexed\":false,\"internalType\":\"structCrisisControlRegistry.CrisisControlEntry\",\"components\":[{\"name\":\"blockNumber\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"l2StartNum\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"l2EndNum\",\"type\":\"uint64\",\"internalType\":\"uint64\"},{\"name\":\"l2StartHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"l2EndHash\",\"type\":\"bytes32\",\"internalType\":\"bytes32\"},{\"name\":\"txHashL1BlockNumbers\",\"type\":\"uint64[]\",\"internalType\":\"uint64[]\"}]}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OwnershipTransferStarted\",\"inputs\":[{\"name\":\"previousOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"newOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"OwnershipTransferred\",\"inputs\":[{\"name\":\"previousOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"},{\"name\":\"newOwner\",\"type\":\"address\",\"indexed\":true,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"RemovedCrisisControl\",\"inputs\":[{\"name\":\"index\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"TxHashes\",\"inputs\":[{\"name\":\"index\",\"type\":\"uint256\",\"indexed\":true,\"internalType\":\"uint256\"},{\"name\":\"txHashes\",\"type\":\"bytes32[]\",\"indexed\":false,\"internalType\":\"bytes32[]\"}],\"anonymous\":false},{\"type\":\"error\",\"name\":\"InvalidInitialization\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"NotInitializing\",\"inputs\":[]},{\"type\":\"error\",\"name\":\"OwnableInvalidOwner\",\"inputs\":[{\"name\":\"owner\",\"type\":\"address\",\"internalType\":\"address\"}]},{\"type\":\"error\",\"name\":\"OwnableUnauthorizedAccount\",\"inputs\":[{\"name\":\"account\",\"type\":\"address\",\"internalType\":\"address\"}]}]",
	Bin: "0x608060405234801562000010575f80fd5b506200001f61dead8062000025565b6200031f565b7ff0c57e16840df040f15088dc2f81fe391c3923bec73e23a9662efc9c229c6a00805468010000000000000000810460ff1615906001600160401b03165f811580156200006f5750825b90505f826001600160401b031660011480156200008b5750303b155b9050811580156200009a575080155b15620000b95760405163f92ee8a960e01b815260040160405180910390fd5b84546001600160401b03191660011785558315620000e857845460ff60401b1916680100000000000000001785555b620000f38762000165565b600380546001600160a01b0319166001600160a01b03881617905583156200015c57845460ff60401b191685556040517fc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2906200015390600190620002e3565b60405180910390a15b50505050505050565b6200016f6200017d565b6200017a81620001ce565b50565b7ff0c57e16840df040f15088dc2f81fe391c3923bec73e23a9662efc9c229c6a005468010000000000000000900460ff16620001cc57604051631afcd79f60e31b815260040160405180910390fd5b565b620001d86200017d565b6001600160a01b0381166200020d575f604051631e4fbdf760e01b81526004016200020491906200030f565b60405180910390fd5b6200017a817f237e158222e3e6968b72b9db0d8043aacf074ad9f650f0d1606b4d82ee432c0080546001600160a01b03191681556200024c8262000250565b5050565b7f9016d09d72d40fdae2fd8ceac6b6234c7706214fd39c1cd1e609a0528c19930080546001600160a01b031981166001600160a01b03848116918217845560405192169182907f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0905f90a3505050565b5f6001600160401b0382165b92915050565b620002dd81620002c0565b82525050565b60208101620002cc8284620002d2565b5f6001600160a01b038216620002cc565b620002dd81620002f3565b60208101620002cc828462000304565b611d45806200032d5f395ff3fe608060405234801561000f575f80fd5b506004361061011c575f3560e01c806379ba5097116100a9578063d32a27d51161006e578063d32a27d514610254578063e2459b521461025c578063e30c39781461026f578063f2fde38b14610277578063ffdab9091461028a575f80fd5b806379ba5097146102095780638da5cb5b146102115780638e56715014610226578063b6466cfb14610239578063bae78d7b14610241575f80fd5b806354fd4d50116100ef57806354fd4d5014610197578063552fd83b146101c857806365e37e2a146101db578063715018a6146101ec578063742a3643146101f4575f80fd5b8063214c549514610120578063453a023f14610142578063485cc955146101625780634d9f155914610177575b5f80fd5b5f5461012c9060ff1681565b60405161013991906111af565b60405180910390f35b6101556101503660046111da565b61029d565b604051610139919061120f565b610175610170366004611241565b6102d7565b005b60035461018a906001600160a01b031681565b60405161013991906112ba565b6101bb60405180604001604052806005815260200164302e302e3160d81b81525081565b604051610139919061131b565b6101756101d636600461134d565b610404565b6004545b60405161013991906113c6565b610175610921565b6101fc610934565b60405161013991906114ae565b610175610a89565b610219610ac8565b60405161013991906114c8565b6101756102343660046115d3565b610afc565b610175610bb9565b6101fc61024f3660046111da565b610be9565b6002546101df565b61017561026a3660046111da565b610d36565b610219610dc6565b61017561028536600461160a565b610dee565b6101756102983660046111da565b610e73565b600481815481106102ac575f80fd5b905f5260205f209060049182820401919006600802915054906101000a90046001600160401b031681565b7ff0c57e16840df040f15088dc2f81fe391c3923bec73e23a9662efc9c229c6a008054600160401b810460ff1615906001600160401b03165f8115801561031b5750825b90505f826001600160401b031660011480156103365750303b155b905081158015610344575080155b156103625760405163f92ee8a960e01b815260040160405180910390fd5b845467ffffffffffffffff19166001178555831561038c57845460ff60401b1916600160401b1785555b61039587610f55565b600380546001600160a01b0319166001600160a01b03881617905583156103fb57845460ff60401b191685556040517fc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2906103f290600190611641565b60405180910390a15b50505050505050565b61040c610f66565b6002545f8115610458576002610423600184611663565b8154811061043357610433611676565b5f918252602090912060049091020154600160801b90046001600160401b031661045a565b5f5b905043600154036104865760405162461bcd60e51b815260040161047d906116d8565b60405180910390fd5b436001555f5460ff16156104ac5760405162461bcd60e51b815260040161047d90611734565b5f876001600160401b0316116104d45760405162461bcd60e51b815260040161047d90611794565b806001600160401b0316876001600160401b0316116105055760405162461bcd60e51b815260040161047d906117fd565b856001600160401b0316876001600160401b0316106105365760405162461bcd60e51b815260040161047d9061185f565b6004546105555760405162461bcd60e51b815260040161047d906118b7565b60045483146105765760405162461bcd60e51b815260040161047d90611915565b6003546040516303f8032160e51b81526001600160a01b0390911690637f006420906105a6908a90600401611942565b602060405180830381865afa9250505080156105df575060408051601f3d908101601f191682019092526105dc9181019061195b565b60015b61064c573d80801561060c576040519150601f19603f3d011682016040523d82523d5f602084013e610611565b606091505b5080515f0361061e575f80fd5b630ef7792360e11b61062f8261198c565b6001600160e01b0319161461064657805181602001fd5b506106da565b60035460405163bf43e6fb60e01b81526001600160a01b039091169063bf43e6fb9061067c9084906004016113c6565b602060405180830381865afa158015610697573d5f803e3d5ffd5b505050506040513d601f19601f820116820180604052508101906106bb91906119e3565b156106d85760405162461bcd60e51b815260040161047d90611a4e565b505b5f6040518060c00160405280436001600160401b03168152602001896001600160401b03168152602001886001600160401b03168152602001878152602001868152602001600480548060200260200160405190810160405280929190818152602001828054801561079a57602002820191905f5260205f20905f905b82829054906101000a90046001600160401b03166001600160401b0316815260200190600801906020826007010492830192600103820291508084116107575790505b505050919092525050600280546001810182555f91909152815160049091027f405787fa12a823e0f2b7631cc41b3ba8828b3321ca811111fa75cd3aa3bb5ace8101805460208086015160408701516001600160401b03908116600160801b0267ffffffffffffffff60801b19928216600160401b026fffffffffffffffffffffffffffffffff199095169190971617929092179190911693909317815560608401517f405787fa12a823e0f2b7631cc41b3ba8828b3321ca811111fa75cd3aa3bb5acf83015560808401517f405787fa12a823e0f2b7631cc41b3ba8828b3321ca811111fa75cd3aa3bb5ad083015560a08401518051949550859491936108c7937f405787fa12a823e0f2b7631cc41b3ba8828b3321ca811111fa75cd3aa3bb5ad101929101906110be565b505050827f94848af41a7f2f28bc2a51b4009179d68055ed7891b772b960ef973fb9e4407b826040516108fa91906114ae565b60405180910390a25f805460ff191660011790556109175f600455565b5050505050505050565b610929610f66565b6109325f610f98565b565b6040805160c0810182525f808252602082018190529181018290526060808201839052608082019290925260a0810191909152600254806109875760405162461bcd60e51b815260040161047d90611a5e565b6002610994600183611663565b815481106109a4576109a4611676565b5f9182526020918290206040805160c081018252600490930290910180546001600160401b038082168552600160401b8204811685870152600160801b909104168383015260018101546060840152600281015460808401526003810180548351818702810187019094528084529394919360a086019392830182828015610a7a57602002820191905f5260205f20905f905b82829054906101000a90046001600160401b03166001600160401b031681526020019060080190602082600701049283019260010382029150808411610a375790505b50505050508152505091505090565b3380610a93610dc6565b6001600160a01b031614610abc578060405163118cdaa760e01b815260040161047d91906114c8565b610ac581610f98565b50565b5f807f9016d09d72d40fdae2fd8ceac6b6234c7706214fd39c1cd1e609a0528c1993005b546001600160a01b031692915050565b610b04610f66565b5f815111610b245760405162461bcd60e51b815260040161047d90611ae4565b600480546001810182555f8290529081047f8a35acfbc15ff81a39ae7d344fd709f28e8600b4aa8c65c6b64bfe7fe36bd19b0180546001600160401b03438116600860038616026101000a90810291021990911617905560405181907fc818986045f05bb54c29580fdd0a99d4eb248598ef78586bff8979ee827c318590610bad908590611b3b565b60405180910390a25050565b610bc1610f66565b600454610be05760405162461bcd60e51b815260040161047d90611b93565b6109325f600455565b6040805160c0810182525f808252602082018190529181018290526060808201839052608082019290925260a08101919091526002548210610c3d5760405162461bcd60e51b815260040161047d90611be8565b60028281548110610c5057610c50611676565b5f9182526020918290206040805160c081018252600490930290910180546001600160401b038082168552600160401b8204811685870152600160801b909104168383015260018101546060840152600281015460808401526003810180548351818702810187019094528084529394919360a086019392830182828015610d2657602002820191905f5260205f20905f905b82829054906101000a90046001600160401b03166001600160401b031681526020019060080190602082600701049283019260010382029150808411610ce35790505b5050505050815250509050919050565b610d3e610f66565b5f5460ff16610d5f5760405162461bcd60e51b815260040161047d90611c42565b6002545f90610d7090600190611663565b9050818114610d915760405162461bcd60e51b815260040161047d90611cab565b5f805460ff1916815560405183917f38722d7c724c63dfc7f0d3ab74de1faf22c3ea1df027464129e4c09d1eeafc1b91a25050565b5f807f237e158222e3e6968b72b9db0d8043aacf074ad9f650f0d1606b4d82ee432c00610aec565b610df6610f66565b7f237e158222e3e6968b72b9db0d8043aacf074ad9f650f0d1606b4d82ee432c0080546001600160a01b0319166001600160a01b0383169081178255610e3a610ac8565b6001600160a01b03167f38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e2270060405160405180910390a35050565b610e7b610f66565b5f5460ff16610e9c5760405162461bcd60e51b815260040161047d90611c42565b6002545f90610ead90600190611663565b9050818114610ece5760405162461bcd60e51b815260040161047d90611d14565b6002805480610edf57610edf611d24565b5f8281526020812060045f199093019283020180546001600160c01b0319168155600181018290556002810182905590610f1c6003830182611173565b505090555f805460ff1916815560405183917f252a440401575982488ed06e89ac226ac9efd1bb48e2f59c76e60cb75a83bc0f91a25050565b610f5d610fd4565b610ac58161101d565b33610f6f610ac8565b6001600160a01b031614610932573360405163118cdaa760e01b815260040161047d91906114c8565b7f237e158222e3e6968b72b9db0d8043aacf074ad9f650f0d1606b4d82ee432c0080546001600160a01b0319168155610fd08261104e565b5050565b7ff0c57e16840df040f15088dc2f81fe391c3923bec73e23a9662efc9c229c6a0054600160401b900460ff1661093257604051631afcd79f60e31b815260040160405180910390fd5b611025610fd4565b6001600160a01b038116610abc575f604051631e4fbdf760e01b815260040161047d91906114c8565b7f9016d09d72d40fdae2fd8ceac6b6234c7706214fd39c1cd1e609a0528c19930080546001600160a01b031981166001600160a01b03848116918217845560405192169182907f8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0905f90a3505050565b828054828255905f5260205f2090600301600490048101928215611163579160200282015f5b8382111561112e57835183826101000a8154816001600160401b0302191690836001600160401b0316021790555092602001926008016020816007010492830192600103026110e4565b80156111615782816101000a8154906001600160401b03021916905560080160208160070104928301926001030261112e565b505b5061116f929150611191565b5090565b5080545f825560030160049004905f5260205f2090810190610ac591905b5b8082111561116f575f8155600101611192565b8015155b82525050565b602081016111bd82846111a5565b92915050565b805b8114610ac5575f80fd5b80356111bd816111c3565b5f602082840312156111ed576111ed5f80fd5b5f6111f884846111cf565b949350505050565b6001600160401b0381166111a9565b602081016111bd8284611200565b5f6001600160a01b0382166111bd565b6111c58161121d565b80356111bd8161122d565b5f8060408385031215611255576112555f80fd5b5f6112608585611236565b925050602061127185828601611236565b9150509250929050565b5f6111bd6001600160a01b038316611291565b90565b6001600160a01b031690565b5f6111bd8261127b565b5f6111bd8261129d565b6111a9816112a7565b602081016111bd82846112b1565b5f5b838110156112e25781810151838201526020016112ca565b50505f910152565b5f6112f3825190565b80845260208401935061130a8185602086016112c8565b601f01601f19169290920192915050565b6020808252810161132c81846112ea565b9392505050565b6001600160401b0381166111c5565b80356111bd81611333565b5f805f805f60a08688031215611364576113645f80fd5b5f61136f8888611342565b955050602061138088828901611342565b9450506040611391888289016111cf565b93505060606113a2888289016111cf565b92505060806113b3888289016111cf565b9150509295509295909350565b806111a9565b602081016111bd82846113c0565b5f6113df8383611200565b505060200190565b5f6113f0825190565b8084526020938401938301805f5b8381101561142357815161141288826113d4565b9750602083019250506001016113fe565b509495945050505050565b80515f9060c08401906114418582611200565b5060208301516114546020860182611200565b5060408301516114676040860182611200565b50606083015161147a60608601826113c0565b50608083015161148d60808601826113c0565b5060a083015184820360a08601526114a582826113e7565b95945050505050565b6020808252810161132c818461142e565b6111a98161121d565b602081016111bd82846114bf565b634e487b7160e01b5f52604160045260245ffd5b601f19601f83011681018181106001600160401b038211171561150f5761150f6114d6565b6040525050565b5f61152060405190565b905061152c82826114ea565b919050565b5f6001600160401b03821115611549576115496114d6565b5060209081020190565b5f61156561156084611531565b611516565b83815290506020808201908402830185811115611583576115835f80fd5b835b818110156115a7578061159888826111cf565b84525060209283019201611585565b5050509392505050565b5f82601f8301126115c3576115c35f80fd5b81356111f8848260208601611553565b5f602082840312156115e6576115e65f80fd5b81356001600160401b038111156115fe576115fe5f80fd5b6111f8848285016115b1565b5f6020828403121561161d5761161d5f80fd5b5f6111f88484611236565b5f6001600160401b0382166111bd565b6111a981611628565b602081016111bd8284611638565b634e487b7160e01b5f52601160045260245ffd5b818103818111156111bd576111bd61164f565b634e487b7160e01b5f52603260045260245ffd5b602f81525f602082017f437269736973436f6e74726f6c52656769737472793a206f6e6c79206f6e652081526e656e7472792070657220626c6f636b60881b602082015291505b5060400190565b602080825281016111bd8161168a565b603081525f602082017f437269736973436f6e74726f6c52656769737472793a2066696e616c697a652081526f1b185cdd08195b9d1c9e48199a5c9cdd60821b602082015291506116d1565b602080825281016111bd816116e8565b603481525f602082017f437269736973436f6e74726f6c52656769737472793a20737461727420626c6f815273636b2063616e6e6f742062652067656e6573697360601b602082015291506116d1565b602080825281016111bd81611744565b603881525f602082017f437269736973436f6e74726f6c52656769737472793a206c61737420656e747281527f79206f7665726c61707320776974682074686973206f6e650000000000000000602082015291506116d1565b602080825281016111bd816117a4565b603681525f602082017f437269736973436f6e74726f6c52656769737472793a20737461727420626c6f815275636b206d757374206265203c20656e6420626c6f636b60501b602082015291506116d1565b602080825281016111bd8161180d565b602c81525f602082017f437269736973436f6e74726f6c52656769737472793a206e6f2074782068617381526b1a195cc81c9958dbdc99195960a21b602082015291506116d1565b602080825281016111bd8161186f565b603281525f602082017f437269736973436f6e74726f6c52656769737472793a206275696c6420656e748152710e4f240d8cadccee8d040dad2e6dac2e8c6d60731b602082015291506116d1565b602080825281016111bd816118c7565b5f6111bd61128e6001600160401b03841681565b6111a981611925565b602081016111bd8284611939565b80516111bd816111c3565b5f6020828403121561196e5761196e5f80fd5b5f6111f88484611950565b5f6111bd82516001600160e01b03191690565b5f611995825190565b602083016119a281611979565b925060048210156119c9576119c46001600160e01b0319836004036008021b90565b831692505b5050919050565b8015156111c5565b80516111bd816119d0565b5f602082840312156119f6576119f65f80fd5b5f6111f884846119d8565b603181525f602082017f437269736973436f6e74726f6c52656769737472793a20737461727420697320815270185b1c9958591e48199a5b985b1a5e9959607a1b602082015291506116d1565b602080825281016111bd81611a01565b602080825281016111bd81601c81527f437269736973436f6e74726f6c52656769737472793a20656d70747900000000602082015260400190565b602f81525f602082017f437269736973436f6e74726f6c52656769737472793a2074784861736865732081526e63616e6e6f7420626520656d70747960881b602082015291506116d1565b602080825281016111bd81611a99565b5f6113df83836113c0565b5f611b08825190565b8084526020938401938301805f5b83811015611423578151611b2a8882611af4565b975060208301925050600101611b16565b6020808252810161132c8184611aff565b602b81525f602082017f437269736973436f6e74726f6c52656769737472793a206e6f20656e7472792081526a18995a5b99c8189d5a5b1d60aa1b602082015291506116d1565b602080825281016111bd81611b4c565b602981525f602082017f437269736973436f6e74726f6c52656769737472793a20696e646578206f7574815268206f662072616e676560b81b602082015291506116d1565b602080825281016111bd81611ba3565b602e81525f602082017f437269736973436f6e74726f6c52656769737472793a206e6f2070656e64696e81526d33903334b730b634bd30ba34b7b760911b602082015291506116d1565b602080825281016111bd81611bf8565b603981525f602082017f437269736973436f6e74726f6c52656769737472793a20747279696e6720746f81527f20636f6e6669726d206e6f6e2d6c617465737420656e74727900000000000000602082015291506116d1565b602080825281016111bd81611c52565b603881525f602082017f437269736973436f6e74726f6c52656769737472793a20747279696e6720746f81527f2072656d6f7665206e6f6e2d6c617465737420656e7472790000000000000000602082015291506116d1565b602080825281016111bd81611cbb565b634e487b7160e01b5f52603160045260245ffdfea164736f6c6343000814000a",
}

// CrisisControlRegistryABI is the input ABI used to generate the binding from.
// Deprecated: Use CrisisControlRegistryMetaData.ABI instead.
var CrisisControlRegistryABI = CrisisControlRegistryMetaData.ABI

// CrisisControlRegistryBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use CrisisControlRegistryMetaData.Bin instead.
var CrisisControlRegistryBin = CrisisControlRegistryMetaData.Bin

// DeployCrisisControlRegistry deploys a new Ethereum contract, binding an instance of CrisisControlRegistry to it.
func DeployCrisisControlRegistry(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *CrisisControlRegistry, error) {
	parsed, err := CrisisControlRegistryMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(CrisisControlRegistryBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &CrisisControlRegistry{CrisisControlRegistryCaller: CrisisControlRegistryCaller{contract: contract}, CrisisControlRegistryTransactor: CrisisControlRegistryTransactor{contract: contract}, CrisisControlRegistryFilterer: CrisisControlRegistryFilterer{contract: contract}}, nil
}

// CrisisControlRegistry is an auto generated Go binding around an Ethereum contract.
type CrisisControlRegistry struct {
	CrisisControlRegistryCaller     // Read-only binding to the contract
	CrisisControlRegistryTransactor // Write-only binding to the contract
	CrisisControlRegistryFilterer   // Log filterer for contract events
}

// CrisisControlRegistryCaller is an auto generated read-only Go binding around an Ethereum contract.
type CrisisControlRegistryCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CrisisControlRegistryTransactor is an auto generated write-only Go binding around an Ethereum contract.
type CrisisControlRegistryTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CrisisControlRegistryFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type CrisisControlRegistryFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// CrisisControlRegistrySession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type CrisisControlRegistrySession struct {
	Contract     *CrisisControlRegistry // Generic contract binding to set the session for
	CallOpts     bind.CallOpts          // Call options to use throughout this session
	TransactOpts bind.TransactOpts      // Transaction auth options to use throughout this session
}

// CrisisControlRegistryCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type CrisisControlRegistryCallerSession struct {
	Contract *CrisisControlRegistryCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts                // Call options to use throughout this session
}

// CrisisControlRegistryTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type CrisisControlRegistryTransactorSession struct {
	Contract     *CrisisControlRegistryTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts                // Transaction auth options to use throughout this session
}

// CrisisControlRegistryRaw is an auto generated low-level Go binding around an Ethereum contract.
type CrisisControlRegistryRaw struct {
	Contract *CrisisControlRegistry // Generic contract binding to access the raw methods on
}

// CrisisControlRegistryCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type CrisisControlRegistryCallerRaw struct {
	Contract *CrisisControlRegistryCaller // Generic read-only contract binding to access the raw methods on
}

// CrisisControlRegistryTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type CrisisControlRegistryTransactorRaw struct {
	Contract *CrisisControlRegistryTransactor // Generic write-only contract binding to access the raw methods on
}

// NewCrisisControlRegistry creates a new instance of CrisisControlRegistry, bound to a specific deployed contract.
func NewCrisisControlRegistry(address common.Address, backend bind.ContractBackend) (*CrisisControlRegistry, error) {
	contract, err := bindCrisisControlRegistry(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &CrisisControlRegistry{CrisisControlRegistryCaller: CrisisControlRegistryCaller{contract: contract}, CrisisControlRegistryTransactor: CrisisControlRegistryTransactor{contract: contract}, CrisisControlRegistryFilterer: CrisisControlRegistryFilterer{contract: contract}}, nil
}

// NewCrisisControlRegistryCaller creates a new read-only instance of CrisisControlRegistry, bound to a specific deployed contract.
func NewCrisisControlRegistryCaller(address common.Address, caller bind.ContractCaller) (*CrisisControlRegistryCaller, error) {
	contract, err := bindCrisisControlRegistry(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &CrisisControlRegistryCaller{contract: contract}, nil
}

// NewCrisisControlRegistryTransactor creates a new write-only instance of CrisisControlRegistry, bound to a specific deployed contract.
func NewCrisisControlRegistryTransactor(address common.Address, transactor bind.ContractTransactor) (*CrisisControlRegistryTransactor, error) {
	contract, err := bindCrisisControlRegistry(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &CrisisControlRegistryTransactor{contract: contract}, nil
}

// NewCrisisControlRegistryFilterer creates a new log filterer instance of CrisisControlRegistry, bound to a specific deployed contract.
func NewCrisisControlRegistryFilterer(address common.Address, filterer bind.ContractFilterer) (*CrisisControlRegistryFilterer, error) {
	contract, err := bindCrisisControlRegistry(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &CrisisControlRegistryFilterer{contract: contract}, nil
}

// bindCrisisControlRegistry binds a generic wrapper to an already deployed contract.
func bindCrisisControlRegistry(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := CrisisControlRegistryMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_CrisisControlRegistry *CrisisControlRegistryRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _CrisisControlRegistry.Contract.CrisisControlRegistryCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_CrisisControlRegistry *CrisisControlRegistryRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CrisisControlRegistry.Contract.CrisisControlRegistryTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_CrisisControlRegistry *CrisisControlRegistryRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _CrisisControlRegistry.Contract.CrisisControlRegistryTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_CrisisControlRegistry *CrisisControlRegistryCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _CrisisControlRegistry.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_CrisisControlRegistry *CrisisControlRegistryTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CrisisControlRegistry.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_CrisisControlRegistry *CrisisControlRegistryTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _CrisisControlRegistry.Contract.contract.Transact(opts, method, params...)
}

// BuildEntryBlocks is a free data retrieval call binding the contract method 0x453a023f.
//
// Solidity: function buildEntryBlocks(uint256 ) view returns(uint64)
func (_CrisisControlRegistry *CrisisControlRegistryCaller) BuildEntryBlocks(opts *bind.CallOpts, arg0 *big.Int) (uint64, error) {
	var out []interface{}
	err := _CrisisControlRegistry.contract.Call(opts, &out, "buildEntryBlocks", arg0)

	if err != nil {
		return *new(uint64), err
	}

	out0 := *abi.ConvertType(out[0], new(uint64)).(*uint64)

	return out0, err

}

// BuildEntryBlocks is a free data retrieval call binding the contract method 0x453a023f.
//
// Solidity: function buildEntryBlocks(uint256 ) view returns(uint64)
func (_CrisisControlRegistry *CrisisControlRegistrySession) BuildEntryBlocks(arg0 *big.Int) (uint64, error) {
	return _CrisisControlRegistry.Contract.BuildEntryBlocks(&_CrisisControlRegistry.CallOpts, arg0)
}

// BuildEntryBlocks is a free data retrieval call binding the contract method 0x453a023f.
//
// Solidity: function buildEntryBlocks(uint256 ) view returns(uint64)
func (_CrisisControlRegistry *CrisisControlRegistryCallerSession) BuildEntryBlocks(arg0 *big.Int) (uint64, error) {
	return _CrisisControlRegistry.Contract.BuildEntryBlocks(&_CrisisControlRegistry.CallOpts, arg0)
}

// BuildEntryLength is a free data retrieval call binding the contract method 0x65e37e2a.
//
// Solidity: function buildEntryLength() view returns(uint256)
func (_CrisisControlRegistry *CrisisControlRegistryCaller) BuildEntryLength(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _CrisisControlRegistry.contract.Call(opts, &out, "buildEntryLength")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// BuildEntryLength is a free data retrieval call binding the contract method 0x65e37e2a.
//
// Solidity: function buildEntryLength() view returns(uint256)
func (_CrisisControlRegistry *CrisisControlRegistrySession) BuildEntryLength() (*big.Int, error) {
	return _CrisisControlRegistry.Contract.BuildEntryLength(&_CrisisControlRegistry.CallOpts)
}

// BuildEntryLength is a free data retrieval call binding the contract method 0x65e37e2a.
//
// Solidity: function buildEntryLength() view returns(uint256)
func (_CrisisControlRegistry *CrisisControlRegistryCallerSession) BuildEntryLength() (*big.Int, error) {
	return _CrisisControlRegistry.Contract.BuildEntryLength(&_CrisisControlRegistry.CallOpts)
}

// GetEntry is a free data retrieval call binding the contract method 0xbae78d7b.
//
// Solidity: function getEntry(uint256 index) view returns((uint64,uint64,uint64,bytes32,bytes32,uint64[]) entry)
func (_CrisisControlRegistry *CrisisControlRegistryCaller) GetEntry(opts *bind.CallOpts, index *big.Int) (CrisisControlRegistryCrisisControlEntry, error) {
	var out []interface{}
	err := _CrisisControlRegistry.contract.Call(opts, &out, "getEntry", index)

	if err != nil {
		return *new(CrisisControlRegistryCrisisControlEntry), err
	}

	out0 := *abi.ConvertType(out[0], new(CrisisControlRegistryCrisisControlEntry)).(*CrisisControlRegistryCrisisControlEntry)

	return out0, err

}

// GetEntry is a free data retrieval call binding the contract method 0xbae78d7b.
//
// Solidity: function getEntry(uint256 index) view returns((uint64,uint64,uint64,bytes32,bytes32,uint64[]) entry)
func (_CrisisControlRegistry *CrisisControlRegistrySession) GetEntry(index *big.Int) (CrisisControlRegistryCrisisControlEntry, error) {
	return _CrisisControlRegistry.Contract.GetEntry(&_CrisisControlRegistry.CallOpts, index)
}

// GetEntry is a free data retrieval call binding the contract method 0xbae78d7b.
//
// Solidity: function getEntry(uint256 index) view returns((uint64,uint64,uint64,bytes32,bytes32,uint64[]) entry)
func (_CrisisControlRegistry *CrisisControlRegistryCallerSession) GetEntry(index *big.Int) (CrisisControlRegistryCrisisControlEntry, error) {
	return _CrisisControlRegistry.Contract.GetEntry(&_CrisisControlRegistry.CallOpts, index)
}

// L2OutputOracle is a free data retrieval call binding the contract method 0x4d9f1559.
//
// Solidity: function l2OutputOracle() view returns(address)
func (_CrisisControlRegistry *CrisisControlRegistryCaller) L2OutputOracle(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _CrisisControlRegistry.contract.Call(opts, &out, "l2OutputOracle")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// L2OutputOracle is a free data retrieval call binding the contract method 0x4d9f1559.
//
// Solidity: function l2OutputOracle() view returns(address)
func (_CrisisControlRegistry *CrisisControlRegistrySession) L2OutputOracle() (common.Address, error) {
	return _CrisisControlRegistry.Contract.L2OutputOracle(&_CrisisControlRegistry.CallOpts)
}

// L2OutputOracle is a free data retrieval call binding the contract method 0x4d9f1559.
//
// Solidity: function l2OutputOracle() view returns(address)
func (_CrisisControlRegistry *CrisisControlRegistryCallerSession) L2OutputOracle() (common.Address, error) {
	return _CrisisControlRegistry.Contract.L2OutputOracle(&_CrisisControlRegistry.CallOpts)
}

// LatestEntry is a free data retrieval call binding the contract method 0x742a3643.
//
// Solidity: function latestEntry() view returns((uint64,uint64,uint64,bytes32,bytes32,uint64[]) entry)
func (_CrisisControlRegistry *CrisisControlRegistryCaller) LatestEntry(opts *bind.CallOpts) (CrisisControlRegistryCrisisControlEntry, error) {
	var out []interface{}
	err := _CrisisControlRegistry.contract.Call(opts, &out, "latestEntry")

	if err != nil {
		return *new(CrisisControlRegistryCrisisControlEntry), err
	}

	out0 := *abi.ConvertType(out[0], new(CrisisControlRegistryCrisisControlEntry)).(*CrisisControlRegistryCrisisControlEntry)

	return out0, err

}

// LatestEntry is a free data retrieval call binding the contract method 0x742a3643.
//
// Solidity: function latestEntry() view returns((uint64,uint64,uint64,bytes32,bytes32,uint64[]) entry)
func (_CrisisControlRegistry *CrisisControlRegistrySession) LatestEntry() (CrisisControlRegistryCrisisControlEntry, error) {
	return _CrisisControlRegistry.Contract.LatestEntry(&_CrisisControlRegistry.CallOpts)
}

// LatestEntry is a free data retrieval call binding the contract method 0x742a3643.
//
// Solidity: function latestEntry() view returns((uint64,uint64,uint64,bytes32,bytes32,uint64[]) entry)
func (_CrisisControlRegistry *CrisisControlRegistryCallerSession) LatestEntry() (CrisisControlRegistryCrisisControlEntry, error) {
	return _CrisisControlRegistry.Contract.LatestEntry(&_CrisisControlRegistry.CallOpts)
}

// NumEntries is a free data retrieval call binding the contract method 0xd32a27d5.
//
// Solidity: function numEntries() view returns(uint256)
func (_CrisisControlRegistry *CrisisControlRegistryCaller) NumEntries(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _CrisisControlRegistry.contract.Call(opts, &out, "numEntries")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// NumEntries is a free data retrieval call binding the contract method 0xd32a27d5.
//
// Solidity: function numEntries() view returns(uint256)
func (_CrisisControlRegistry *CrisisControlRegistrySession) NumEntries() (*big.Int, error) {
	return _CrisisControlRegistry.Contract.NumEntries(&_CrisisControlRegistry.CallOpts)
}

// NumEntries is a free data retrieval call binding the contract method 0xd32a27d5.
//
// Solidity: function numEntries() view returns(uint256)
func (_CrisisControlRegistry *CrisisControlRegistryCallerSession) NumEntries() (*big.Int, error) {
	return _CrisisControlRegistry.Contract.NumEntries(&_CrisisControlRegistry.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_CrisisControlRegistry *CrisisControlRegistryCaller) Owner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _CrisisControlRegistry.contract.Call(opts, &out, "owner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_CrisisControlRegistry *CrisisControlRegistrySession) Owner() (common.Address, error) {
	return _CrisisControlRegistry.Contract.Owner(&_CrisisControlRegistry.CallOpts)
}

// Owner is a free data retrieval call binding the contract method 0x8da5cb5b.
//
// Solidity: function owner() view returns(address)
func (_CrisisControlRegistry *CrisisControlRegistryCallerSession) Owner() (common.Address, error) {
	return _CrisisControlRegistry.Contract.Owner(&_CrisisControlRegistry.CallOpts)
}

// PendingFinalization is a free data retrieval call binding the contract method 0x214c5495.
//
// Solidity: function pendingFinalization() view returns(bool)
func (_CrisisControlRegistry *CrisisControlRegistryCaller) PendingFinalization(opts *bind.CallOpts) (bool, error) {
	var out []interface{}
	err := _CrisisControlRegistry.contract.Call(opts, &out, "pendingFinalization")

	if err != nil {
		return *new(bool), err
	}

	out0 := *abi.ConvertType(out[0], new(bool)).(*bool)

	return out0, err

}

// PendingFinalization is a free data retrieval call binding the contract method 0x214c5495.
//
// Solidity: function pendingFinalization() view returns(bool)
func (_CrisisControlRegistry *CrisisControlRegistrySession) PendingFinalization() (bool, error) {
	return _CrisisControlRegistry.Contract.PendingFinalization(&_CrisisControlRegistry.CallOpts)
}

// PendingFinalization is a free data retrieval call binding the contract method 0x214c5495.
//
// Solidity: function pendingFinalization() view returns(bool)
func (_CrisisControlRegistry *CrisisControlRegistryCallerSession) PendingFinalization() (bool, error) {
	return _CrisisControlRegistry.Contract.PendingFinalization(&_CrisisControlRegistry.CallOpts)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_CrisisControlRegistry *CrisisControlRegistryCaller) PendingOwner(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _CrisisControlRegistry.contract.Call(opts, &out, "pendingOwner")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_CrisisControlRegistry *CrisisControlRegistrySession) PendingOwner() (common.Address, error) {
	return _CrisisControlRegistry.Contract.PendingOwner(&_CrisisControlRegistry.CallOpts)
}

// PendingOwner is a free data retrieval call binding the contract method 0xe30c3978.
//
// Solidity: function pendingOwner() view returns(address)
func (_CrisisControlRegistry *CrisisControlRegistryCallerSession) PendingOwner() (common.Address, error) {
	return _CrisisControlRegistry.Contract.PendingOwner(&_CrisisControlRegistry.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() view returns(string)
func (_CrisisControlRegistry *CrisisControlRegistryCaller) Version(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _CrisisControlRegistry.contract.Call(opts, &out, "version")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() view returns(string)
func (_CrisisControlRegistry *CrisisControlRegistrySession) Version() (string, error) {
	return _CrisisControlRegistry.Contract.Version(&_CrisisControlRegistry.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() view returns(string)
func (_CrisisControlRegistry *CrisisControlRegistryCallerSession) Version() (string, error) {
	return _CrisisControlRegistry.Contract.Version(&_CrisisControlRegistry.CallOpts)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_CrisisControlRegistry *CrisisControlRegistryTransactor) AcceptOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CrisisControlRegistry.contract.Transact(opts, "acceptOwnership")
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_CrisisControlRegistry *CrisisControlRegistrySession) AcceptOwnership() (*types.Transaction, error) {
	return _CrisisControlRegistry.Contract.AcceptOwnership(&_CrisisControlRegistry.TransactOpts)
}

// AcceptOwnership is a paid mutator transaction binding the contract method 0x79ba5097.
//
// Solidity: function acceptOwnership() returns()
func (_CrisisControlRegistry *CrisisControlRegistryTransactorSession) AcceptOwnership() (*types.Transaction, error) {
	return _CrisisControlRegistry.Contract.AcceptOwnership(&_CrisisControlRegistry.TransactOpts)
}

// BuildEntryAbort is a paid mutator transaction binding the contract method 0xb6466cfb.
//
// Solidity: function buildEntryAbort() returns()
func (_CrisisControlRegistry *CrisisControlRegistryTransactor) BuildEntryAbort(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CrisisControlRegistry.contract.Transact(opts, "buildEntryAbort")
}

// BuildEntryAbort is a paid mutator transaction binding the contract method 0xb6466cfb.
//
// Solidity: function buildEntryAbort() returns()
func (_CrisisControlRegistry *CrisisControlRegistrySession) BuildEntryAbort() (*types.Transaction, error) {
	return _CrisisControlRegistry.Contract.BuildEntryAbort(&_CrisisControlRegistry.TransactOpts)
}

// BuildEntryAbort is a paid mutator transaction binding the contract method 0xb6466cfb.
//
// Solidity: function buildEntryAbort() returns()
func (_CrisisControlRegistry *CrisisControlRegistryTransactorSession) BuildEntryAbort() (*types.Transaction, error) {
	return _CrisisControlRegistry.Contract.BuildEntryAbort(&_CrisisControlRegistry.TransactOpts)
}

// BuildEntryAdd is a paid mutator transaction binding the contract method 0x8e567150.
//
// Solidity: function buildEntryAdd(bytes32[] txHashes) returns()
func (_CrisisControlRegistry *CrisisControlRegistryTransactor) BuildEntryAdd(opts *bind.TransactOpts, txHashes [][32]byte) (*types.Transaction, error) {
	return _CrisisControlRegistry.contract.Transact(opts, "buildEntryAdd", txHashes)
}

// BuildEntryAdd is a paid mutator transaction binding the contract method 0x8e567150.
//
// Solidity: function buildEntryAdd(bytes32[] txHashes) returns()
func (_CrisisControlRegistry *CrisisControlRegistrySession) BuildEntryAdd(txHashes [][32]byte) (*types.Transaction, error) {
	return _CrisisControlRegistry.Contract.BuildEntryAdd(&_CrisisControlRegistry.TransactOpts, txHashes)
}

// BuildEntryAdd is a paid mutator transaction binding the contract method 0x8e567150.
//
// Solidity: function buildEntryAdd(bytes32[] txHashes) returns()
func (_CrisisControlRegistry *CrisisControlRegistryTransactorSession) BuildEntryAdd(txHashes [][32]byte) (*types.Transaction, error) {
	return _CrisisControlRegistry.Contract.BuildEntryAdd(&_CrisisControlRegistry.TransactOpts, txHashes)
}

// ConfirmEntry is a paid mutator transaction binding the contract method 0xe2459b52.
//
// Solidity: function confirmEntry(uint256 idxToFinalize) returns()
func (_CrisisControlRegistry *CrisisControlRegistryTransactor) ConfirmEntry(opts *bind.TransactOpts, idxToFinalize *big.Int) (*types.Transaction, error) {
	return _CrisisControlRegistry.contract.Transact(opts, "confirmEntry", idxToFinalize)
}

// ConfirmEntry is a paid mutator transaction binding the contract method 0xe2459b52.
//
// Solidity: function confirmEntry(uint256 idxToFinalize) returns()
func (_CrisisControlRegistry *CrisisControlRegistrySession) ConfirmEntry(idxToFinalize *big.Int) (*types.Transaction, error) {
	return _CrisisControlRegistry.Contract.ConfirmEntry(&_CrisisControlRegistry.TransactOpts, idxToFinalize)
}

// ConfirmEntry is a paid mutator transaction binding the contract method 0xe2459b52.
//
// Solidity: function confirmEntry(uint256 idxToFinalize) returns()
func (_CrisisControlRegistry *CrisisControlRegistryTransactorSession) ConfirmEntry(idxToFinalize *big.Int) (*types.Transaction, error) {
	return _CrisisControlRegistry.Contract.ConfirmEntry(&_CrisisControlRegistry.TransactOpts, idxToFinalize)
}

// Initialize is a paid mutator transaction binding the contract method 0x485cc955.
//
// Solidity: function initialize(address _owner, address _l2OutputOracle) returns()
func (_CrisisControlRegistry *CrisisControlRegistryTransactor) Initialize(opts *bind.TransactOpts, _owner common.Address, _l2OutputOracle common.Address) (*types.Transaction, error) {
	return _CrisisControlRegistry.contract.Transact(opts, "initialize", _owner, _l2OutputOracle)
}

// Initialize is a paid mutator transaction binding the contract method 0x485cc955.
//
// Solidity: function initialize(address _owner, address _l2OutputOracle) returns()
func (_CrisisControlRegistry *CrisisControlRegistrySession) Initialize(_owner common.Address, _l2OutputOracle common.Address) (*types.Transaction, error) {
	return _CrisisControlRegistry.Contract.Initialize(&_CrisisControlRegistry.TransactOpts, _owner, _l2OutputOracle)
}

// Initialize is a paid mutator transaction binding the contract method 0x485cc955.
//
// Solidity: function initialize(address _owner, address _l2OutputOracle) returns()
func (_CrisisControlRegistry *CrisisControlRegistryTransactorSession) Initialize(_owner common.Address, _l2OutputOracle common.Address) (*types.Transaction, error) {
	return _CrisisControlRegistry.Contract.Initialize(&_CrisisControlRegistry.TransactOpts, _owner, _l2OutputOracle)
}

// RecordEntry is a paid mutator transaction binding the contract method 0x552fd83b.
//
// Solidity: function recordEntry(uint64 l2StartNum, uint64 l2EndNum, bytes32 l2StartHash, bytes32 l2EndHash, uint256 numberOfEntries) returns()
func (_CrisisControlRegistry *CrisisControlRegistryTransactor) RecordEntry(opts *bind.TransactOpts, l2StartNum uint64, l2EndNum uint64, l2StartHash [32]byte, l2EndHash [32]byte, numberOfEntries *big.Int) (*types.Transaction, error) {
	return _CrisisControlRegistry.contract.Transact(opts, "recordEntry", l2StartNum, l2EndNum, l2StartHash, l2EndHash, numberOfEntries)
}

// RecordEntry is a paid mutator transaction binding the contract method 0x552fd83b.
//
// Solidity: function recordEntry(uint64 l2StartNum, uint64 l2EndNum, bytes32 l2StartHash, bytes32 l2EndHash, uint256 numberOfEntries) returns()
func (_CrisisControlRegistry *CrisisControlRegistrySession) RecordEntry(l2StartNum uint64, l2EndNum uint64, l2StartHash [32]byte, l2EndHash [32]byte, numberOfEntries *big.Int) (*types.Transaction, error) {
	return _CrisisControlRegistry.Contract.RecordEntry(&_CrisisControlRegistry.TransactOpts, l2StartNum, l2EndNum, l2StartHash, l2EndHash, numberOfEntries)
}

// RecordEntry is a paid mutator transaction binding the contract method 0x552fd83b.
//
// Solidity: function recordEntry(uint64 l2StartNum, uint64 l2EndNum, bytes32 l2StartHash, bytes32 l2EndHash, uint256 numberOfEntries) returns()
func (_CrisisControlRegistry *CrisisControlRegistryTransactorSession) RecordEntry(l2StartNum uint64, l2EndNum uint64, l2StartHash [32]byte, l2EndHash [32]byte, numberOfEntries *big.Int) (*types.Transaction, error) {
	return _CrisisControlRegistry.Contract.RecordEntry(&_CrisisControlRegistry.TransactOpts, l2StartNum, l2EndNum, l2StartHash, l2EndHash, numberOfEntries)
}

// RemoveEntry is a paid mutator transaction binding the contract method 0xffdab909.
//
// Solidity: function removeEntry(uint256 idxToRemove) returns()
func (_CrisisControlRegistry *CrisisControlRegistryTransactor) RemoveEntry(opts *bind.TransactOpts, idxToRemove *big.Int) (*types.Transaction, error) {
	return _CrisisControlRegistry.contract.Transact(opts, "removeEntry", idxToRemove)
}

// RemoveEntry is a paid mutator transaction binding the contract method 0xffdab909.
//
// Solidity: function removeEntry(uint256 idxToRemove) returns()
func (_CrisisControlRegistry *CrisisControlRegistrySession) RemoveEntry(idxToRemove *big.Int) (*types.Transaction, error) {
	return _CrisisControlRegistry.Contract.RemoveEntry(&_CrisisControlRegistry.TransactOpts, idxToRemove)
}

// RemoveEntry is a paid mutator transaction binding the contract method 0xffdab909.
//
// Solidity: function removeEntry(uint256 idxToRemove) returns()
func (_CrisisControlRegistry *CrisisControlRegistryTransactorSession) RemoveEntry(idxToRemove *big.Int) (*types.Transaction, error) {
	return _CrisisControlRegistry.Contract.RemoveEntry(&_CrisisControlRegistry.TransactOpts, idxToRemove)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_CrisisControlRegistry *CrisisControlRegistryTransactor) RenounceOwnership(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _CrisisControlRegistry.contract.Transact(opts, "renounceOwnership")
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_CrisisControlRegistry *CrisisControlRegistrySession) RenounceOwnership() (*types.Transaction, error) {
	return _CrisisControlRegistry.Contract.RenounceOwnership(&_CrisisControlRegistry.TransactOpts)
}

// RenounceOwnership is a paid mutator transaction binding the contract method 0x715018a6.
//
// Solidity: function renounceOwnership() returns()
func (_CrisisControlRegistry *CrisisControlRegistryTransactorSession) RenounceOwnership() (*types.Transaction, error) {
	return _CrisisControlRegistry.Contract.RenounceOwnership(&_CrisisControlRegistry.TransactOpts)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_CrisisControlRegistry *CrisisControlRegistryTransactor) TransferOwnership(opts *bind.TransactOpts, newOwner common.Address) (*types.Transaction, error) {
	return _CrisisControlRegistry.contract.Transact(opts, "transferOwnership", newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_CrisisControlRegistry *CrisisControlRegistrySession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _CrisisControlRegistry.Contract.TransferOwnership(&_CrisisControlRegistry.TransactOpts, newOwner)
}

// TransferOwnership is a paid mutator transaction binding the contract method 0xf2fde38b.
//
// Solidity: function transferOwnership(address newOwner) returns()
func (_CrisisControlRegistry *CrisisControlRegistryTransactorSession) TransferOwnership(newOwner common.Address) (*types.Transaction, error) {
	return _CrisisControlRegistry.Contract.TransferOwnership(&_CrisisControlRegistry.TransactOpts, newOwner)
}

// CrisisControlRegistryConfirmedCrisisControlIterator is returned from FilterConfirmedCrisisControl and is used to iterate over the raw logs and unpacked data for ConfirmedCrisisControl events raised by the CrisisControlRegistry contract.
type CrisisControlRegistryConfirmedCrisisControlIterator struct {
	Event *CrisisControlRegistryConfirmedCrisisControl // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *CrisisControlRegistryConfirmedCrisisControlIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CrisisControlRegistryConfirmedCrisisControl)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(CrisisControlRegistryConfirmedCrisisControl)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *CrisisControlRegistryConfirmedCrisisControlIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CrisisControlRegistryConfirmedCrisisControlIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CrisisControlRegistryConfirmedCrisisControl represents a ConfirmedCrisisControl event raised by the CrisisControlRegistry contract.
type CrisisControlRegistryConfirmedCrisisControl struct {
	Index *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterConfirmedCrisisControl is a free log retrieval operation binding the contract event 0x38722d7c724c63dfc7f0d3ab74de1faf22c3ea1df027464129e4c09d1eeafc1b.
//
// Solidity: event ConfirmedCrisisControl(uint256 indexed index)
func (_CrisisControlRegistry *CrisisControlRegistryFilterer) FilterConfirmedCrisisControl(opts *bind.FilterOpts, index []*big.Int) (*CrisisControlRegistryConfirmedCrisisControlIterator, error) {

	var indexRule []interface{}
	for _, indexItem := range index {
		indexRule = append(indexRule, indexItem)
	}

	logs, sub, err := _CrisisControlRegistry.contract.FilterLogs(opts, "ConfirmedCrisisControl", indexRule)
	if err != nil {
		return nil, err
	}
	return &CrisisControlRegistryConfirmedCrisisControlIterator{contract: _CrisisControlRegistry.contract, event: "ConfirmedCrisisControl", logs: logs, sub: sub}, nil
}

// WatchConfirmedCrisisControl is a free log subscription operation binding the contract event 0x38722d7c724c63dfc7f0d3ab74de1faf22c3ea1df027464129e4c09d1eeafc1b.
//
// Solidity: event ConfirmedCrisisControl(uint256 indexed index)
func (_CrisisControlRegistry *CrisisControlRegistryFilterer) WatchConfirmedCrisisControl(opts *bind.WatchOpts, sink chan<- *CrisisControlRegistryConfirmedCrisisControl, index []*big.Int) (event.Subscription, error) {

	var indexRule []interface{}
	for _, indexItem := range index {
		indexRule = append(indexRule, indexItem)
	}

	logs, sub, err := _CrisisControlRegistry.contract.WatchLogs(opts, "ConfirmedCrisisControl", indexRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CrisisControlRegistryConfirmedCrisisControl)
				if err := _CrisisControlRegistry.contract.UnpackLog(event, "ConfirmedCrisisControl", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseConfirmedCrisisControl is a log parse operation binding the contract event 0x38722d7c724c63dfc7f0d3ab74de1faf22c3ea1df027464129e4c09d1eeafc1b.
//
// Solidity: event ConfirmedCrisisControl(uint256 indexed index)
func (_CrisisControlRegistry *CrisisControlRegistryFilterer) ParseConfirmedCrisisControl(log types.Log) (*CrisisControlRegistryConfirmedCrisisControl, error) {
	event := new(CrisisControlRegistryConfirmedCrisisControl)
	if err := _CrisisControlRegistry.contract.UnpackLog(event, "ConfirmedCrisisControl", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CrisisControlRegistryInitializedIterator is returned from FilterInitialized and is used to iterate over the raw logs and unpacked data for Initialized events raised by the CrisisControlRegistry contract.
type CrisisControlRegistryInitializedIterator struct {
	Event *CrisisControlRegistryInitialized // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *CrisisControlRegistryInitializedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CrisisControlRegistryInitialized)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(CrisisControlRegistryInitialized)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *CrisisControlRegistryInitializedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CrisisControlRegistryInitializedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CrisisControlRegistryInitialized represents a Initialized event raised by the CrisisControlRegistry contract.
type CrisisControlRegistryInitialized struct {
	Version uint64
	Raw     types.Log // Blockchain specific contextual infos
}

// FilterInitialized is a free log retrieval operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_CrisisControlRegistry *CrisisControlRegistryFilterer) FilterInitialized(opts *bind.FilterOpts) (*CrisisControlRegistryInitializedIterator, error) {

	logs, sub, err := _CrisisControlRegistry.contract.FilterLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return &CrisisControlRegistryInitializedIterator{contract: _CrisisControlRegistry.contract, event: "Initialized", logs: logs, sub: sub}, nil
}

// WatchInitialized is a free log subscription operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_CrisisControlRegistry *CrisisControlRegistryFilterer) WatchInitialized(opts *bind.WatchOpts, sink chan<- *CrisisControlRegistryInitialized) (event.Subscription, error) {

	logs, sub, err := _CrisisControlRegistry.contract.WatchLogs(opts, "Initialized")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CrisisControlRegistryInitialized)
				if err := _CrisisControlRegistry.contract.UnpackLog(event, "Initialized", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseInitialized is a log parse operation binding the contract event 0xc7f505b2f371ae2175ee4913f4499e1f2633a7b5936321eed1cdaeb6115181d2.
//
// Solidity: event Initialized(uint64 version)
func (_CrisisControlRegistry *CrisisControlRegistryFilterer) ParseInitialized(log types.Log) (*CrisisControlRegistryInitialized, error) {
	event := new(CrisisControlRegistryInitialized)
	if err := _CrisisControlRegistry.contract.UnpackLog(event, "Initialized", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CrisisControlRegistryNewCrisisControlIterator is returned from FilterNewCrisisControl and is used to iterate over the raw logs and unpacked data for NewCrisisControl events raised by the CrisisControlRegistry contract.
type CrisisControlRegistryNewCrisisControlIterator struct {
	Event *CrisisControlRegistryNewCrisisControl // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *CrisisControlRegistryNewCrisisControlIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CrisisControlRegistryNewCrisisControl)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(CrisisControlRegistryNewCrisisControl)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *CrisisControlRegistryNewCrisisControlIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CrisisControlRegistryNewCrisisControlIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CrisisControlRegistryNewCrisisControl represents a NewCrisisControl event raised by the CrisisControlRegistry contract.
type CrisisControlRegistryNewCrisisControl struct {
	Index *big.Int
	Entry CrisisControlRegistryCrisisControlEntry
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterNewCrisisControl is a free log retrieval operation binding the contract event 0x94848af41a7f2f28bc2a51b4009179d68055ed7891b772b960ef973fb9e4407b.
//
// Solidity: event NewCrisisControl(uint256 indexed index, (uint64,uint64,uint64,bytes32,bytes32,uint64[]) entry)
func (_CrisisControlRegistry *CrisisControlRegistryFilterer) FilterNewCrisisControl(opts *bind.FilterOpts, index []*big.Int) (*CrisisControlRegistryNewCrisisControlIterator, error) {

	var indexRule []interface{}
	for _, indexItem := range index {
		indexRule = append(indexRule, indexItem)
	}

	logs, sub, err := _CrisisControlRegistry.contract.FilterLogs(opts, "NewCrisisControl", indexRule)
	if err != nil {
		return nil, err
	}
	return &CrisisControlRegistryNewCrisisControlIterator{contract: _CrisisControlRegistry.contract, event: "NewCrisisControl", logs: logs, sub: sub}, nil
}

// WatchNewCrisisControl is a free log subscription operation binding the contract event 0x94848af41a7f2f28bc2a51b4009179d68055ed7891b772b960ef973fb9e4407b.
//
// Solidity: event NewCrisisControl(uint256 indexed index, (uint64,uint64,uint64,bytes32,bytes32,uint64[]) entry)
func (_CrisisControlRegistry *CrisisControlRegistryFilterer) WatchNewCrisisControl(opts *bind.WatchOpts, sink chan<- *CrisisControlRegistryNewCrisisControl, index []*big.Int) (event.Subscription, error) {

	var indexRule []interface{}
	for _, indexItem := range index {
		indexRule = append(indexRule, indexItem)
	}

	logs, sub, err := _CrisisControlRegistry.contract.WatchLogs(opts, "NewCrisisControl", indexRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CrisisControlRegistryNewCrisisControl)
				if err := _CrisisControlRegistry.contract.UnpackLog(event, "NewCrisisControl", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseNewCrisisControl is a log parse operation binding the contract event 0x94848af41a7f2f28bc2a51b4009179d68055ed7891b772b960ef973fb9e4407b.
//
// Solidity: event NewCrisisControl(uint256 indexed index, (uint64,uint64,uint64,bytes32,bytes32,uint64[]) entry)
func (_CrisisControlRegistry *CrisisControlRegistryFilterer) ParseNewCrisisControl(log types.Log) (*CrisisControlRegistryNewCrisisControl, error) {
	event := new(CrisisControlRegistryNewCrisisControl)
	if err := _CrisisControlRegistry.contract.UnpackLog(event, "NewCrisisControl", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CrisisControlRegistryOwnershipTransferStartedIterator is returned from FilterOwnershipTransferStarted and is used to iterate over the raw logs and unpacked data for OwnershipTransferStarted events raised by the CrisisControlRegistry contract.
type CrisisControlRegistryOwnershipTransferStartedIterator struct {
	Event *CrisisControlRegistryOwnershipTransferStarted // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *CrisisControlRegistryOwnershipTransferStartedIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CrisisControlRegistryOwnershipTransferStarted)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(CrisisControlRegistryOwnershipTransferStarted)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *CrisisControlRegistryOwnershipTransferStartedIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CrisisControlRegistryOwnershipTransferStartedIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CrisisControlRegistryOwnershipTransferStarted represents a OwnershipTransferStarted event raised by the CrisisControlRegistry contract.
type CrisisControlRegistryOwnershipTransferStarted struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferStarted is a free log retrieval operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_CrisisControlRegistry *CrisisControlRegistryFilterer) FilterOwnershipTransferStarted(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*CrisisControlRegistryOwnershipTransferStartedIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _CrisisControlRegistry.contract.FilterLogs(opts, "OwnershipTransferStarted", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &CrisisControlRegistryOwnershipTransferStartedIterator{contract: _CrisisControlRegistry.contract, event: "OwnershipTransferStarted", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferStarted is a free log subscription operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_CrisisControlRegistry *CrisisControlRegistryFilterer) WatchOwnershipTransferStarted(opts *bind.WatchOpts, sink chan<- *CrisisControlRegistryOwnershipTransferStarted, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _CrisisControlRegistry.contract.WatchLogs(opts, "OwnershipTransferStarted", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CrisisControlRegistryOwnershipTransferStarted)
				if err := _CrisisControlRegistry.contract.UnpackLog(event, "OwnershipTransferStarted", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOwnershipTransferStarted is a log parse operation binding the contract event 0x38d16b8cac22d99fc7c124b9cd0de2d3fa1faef420bfe791d8c362d765e22700.
//
// Solidity: event OwnershipTransferStarted(address indexed previousOwner, address indexed newOwner)
func (_CrisisControlRegistry *CrisisControlRegistryFilterer) ParseOwnershipTransferStarted(log types.Log) (*CrisisControlRegistryOwnershipTransferStarted, error) {
	event := new(CrisisControlRegistryOwnershipTransferStarted)
	if err := _CrisisControlRegistry.contract.UnpackLog(event, "OwnershipTransferStarted", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CrisisControlRegistryOwnershipTransferredIterator is returned from FilterOwnershipTransferred and is used to iterate over the raw logs and unpacked data for OwnershipTransferred events raised by the CrisisControlRegistry contract.
type CrisisControlRegistryOwnershipTransferredIterator struct {
	Event *CrisisControlRegistryOwnershipTransferred // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *CrisisControlRegistryOwnershipTransferredIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CrisisControlRegistryOwnershipTransferred)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(CrisisControlRegistryOwnershipTransferred)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *CrisisControlRegistryOwnershipTransferredIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CrisisControlRegistryOwnershipTransferredIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CrisisControlRegistryOwnershipTransferred represents a OwnershipTransferred event raised by the CrisisControlRegistry contract.
type CrisisControlRegistryOwnershipTransferred struct {
	PreviousOwner common.Address
	NewOwner      common.Address
	Raw           types.Log // Blockchain specific contextual infos
}

// FilterOwnershipTransferred is a free log retrieval operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_CrisisControlRegistry *CrisisControlRegistryFilterer) FilterOwnershipTransferred(opts *bind.FilterOpts, previousOwner []common.Address, newOwner []common.Address) (*CrisisControlRegistryOwnershipTransferredIterator, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _CrisisControlRegistry.contract.FilterLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return &CrisisControlRegistryOwnershipTransferredIterator{contract: _CrisisControlRegistry.contract, event: "OwnershipTransferred", logs: logs, sub: sub}, nil
}

// WatchOwnershipTransferred is a free log subscription operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_CrisisControlRegistry *CrisisControlRegistryFilterer) WatchOwnershipTransferred(opts *bind.WatchOpts, sink chan<- *CrisisControlRegistryOwnershipTransferred, previousOwner []common.Address, newOwner []common.Address) (event.Subscription, error) {

	var previousOwnerRule []interface{}
	for _, previousOwnerItem := range previousOwner {
		previousOwnerRule = append(previousOwnerRule, previousOwnerItem)
	}
	var newOwnerRule []interface{}
	for _, newOwnerItem := range newOwner {
		newOwnerRule = append(newOwnerRule, newOwnerItem)
	}

	logs, sub, err := _CrisisControlRegistry.contract.WatchLogs(opts, "OwnershipTransferred", previousOwnerRule, newOwnerRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CrisisControlRegistryOwnershipTransferred)
				if err := _CrisisControlRegistry.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseOwnershipTransferred is a log parse operation binding the contract event 0x8be0079c531659141344cd1fd0a4f28419497f9722a3daafe3b4186f6b6457e0.
//
// Solidity: event OwnershipTransferred(address indexed previousOwner, address indexed newOwner)
func (_CrisisControlRegistry *CrisisControlRegistryFilterer) ParseOwnershipTransferred(log types.Log) (*CrisisControlRegistryOwnershipTransferred, error) {
	event := new(CrisisControlRegistryOwnershipTransferred)
	if err := _CrisisControlRegistry.contract.UnpackLog(event, "OwnershipTransferred", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CrisisControlRegistryRemovedCrisisControlIterator is returned from FilterRemovedCrisisControl and is used to iterate over the raw logs and unpacked data for RemovedCrisisControl events raised by the CrisisControlRegistry contract.
type CrisisControlRegistryRemovedCrisisControlIterator struct {
	Event *CrisisControlRegistryRemovedCrisisControl // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *CrisisControlRegistryRemovedCrisisControlIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CrisisControlRegistryRemovedCrisisControl)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(CrisisControlRegistryRemovedCrisisControl)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *CrisisControlRegistryRemovedCrisisControlIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CrisisControlRegistryRemovedCrisisControlIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CrisisControlRegistryRemovedCrisisControl represents a RemovedCrisisControl event raised by the CrisisControlRegistry contract.
type CrisisControlRegistryRemovedCrisisControl struct {
	Index *big.Int
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterRemovedCrisisControl is a free log retrieval operation binding the contract event 0x252a440401575982488ed06e89ac226ac9efd1bb48e2f59c76e60cb75a83bc0f.
//
// Solidity: event RemovedCrisisControl(uint256 indexed index)
func (_CrisisControlRegistry *CrisisControlRegistryFilterer) FilterRemovedCrisisControl(opts *bind.FilterOpts, index []*big.Int) (*CrisisControlRegistryRemovedCrisisControlIterator, error) {

	var indexRule []interface{}
	for _, indexItem := range index {
		indexRule = append(indexRule, indexItem)
	}

	logs, sub, err := _CrisisControlRegistry.contract.FilterLogs(opts, "RemovedCrisisControl", indexRule)
	if err != nil {
		return nil, err
	}
	return &CrisisControlRegistryRemovedCrisisControlIterator{contract: _CrisisControlRegistry.contract, event: "RemovedCrisisControl", logs: logs, sub: sub}, nil
}

// WatchRemovedCrisisControl is a free log subscription operation binding the contract event 0x252a440401575982488ed06e89ac226ac9efd1bb48e2f59c76e60cb75a83bc0f.
//
// Solidity: event RemovedCrisisControl(uint256 indexed index)
func (_CrisisControlRegistry *CrisisControlRegistryFilterer) WatchRemovedCrisisControl(opts *bind.WatchOpts, sink chan<- *CrisisControlRegistryRemovedCrisisControl, index []*big.Int) (event.Subscription, error) {

	var indexRule []interface{}
	for _, indexItem := range index {
		indexRule = append(indexRule, indexItem)
	}

	logs, sub, err := _CrisisControlRegistry.contract.WatchLogs(opts, "RemovedCrisisControl", indexRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CrisisControlRegistryRemovedCrisisControl)
				if err := _CrisisControlRegistry.contract.UnpackLog(event, "RemovedCrisisControl", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseRemovedCrisisControl is a log parse operation binding the contract event 0x252a440401575982488ed06e89ac226ac9efd1bb48e2f59c76e60cb75a83bc0f.
//
// Solidity: event RemovedCrisisControl(uint256 indexed index)
func (_CrisisControlRegistry *CrisisControlRegistryFilterer) ParseRemovedCrisisControl(log types.Log) (*CrisisControlRegistryRemovedCrisisControl, error) {
	event := new(CrisisControlRegistryRemovedCrisisControl)
	if err := _CrisisControlRegistry.contract.UnpackLog(event, "RemovedCrisisControl", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// CrisisControlRegistryTxHashesIterator is returned from FilterTxHashes and is used to iterate over the raw logs and unpacked data for TxHashes events raised by the CrisisControlRegistry contract.
type CrisisControlRegistryTxHashesIterator struct {
	Event *CrisisControlRegistryTxHashes // Event containing the contract specifics and raw log

	contract *bind.BoundContract // Generic contract to use for unpacking event data
	event    string              // Event name to use for unpacking event data

	logs chan types.Log        // Log channel receiving the found contract events
	sub  ethereum.Subscription // Subscription for errors, completion and termination
	done bool                  // Whether the subscription completed delivering logs
	fail error                 // Occurred error to stop iteration
}

// Next advances the iterator to the subsequent event, returning whether there
// are any more events found. In case of a retrieval or parsing error, false is
// returned and Error() can be queried for the exact failure.
func (it *CrisisControlRegistryTxHashesIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(CrisisControlRegistryTxHashes)
			if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
				it.fail = err
				return false
			}
			it.Event.Raw = log
			return true

		default:
			return false
		}
	}
	// Iterator still in progress, wait for either a data or an error event
	select {
	case log := <-it.logs:
		it.Event = new(CrisisControlRegistryTxHashes)
		if err := it.contract.UnpackLog(it.Event, it.event, log); err != nil {
			it.fail = err
			return false
		}
		it.Event.Raw = log
		return true

	case err := <-it.sub.Err():
		it.done = true
		it.fail = err
		return it.Next()
	}
}

// Error returns any retrieval or parsing error occurred during filtering.
func (it *CrisisControlRegistryTxHashesIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *CrisisControlRegistryTxHashesIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// CrisisControlRegistryTxHashes represents a TxHashes event raised by the CrisisControlRegistry contract.
type CrisisControlRegistryTxHashes struct {
	Index    *big.Int
	TxHashes [][32]byte
	Raw      types.Log // Blockchain specific contextual infos
}

// FilterTxHashes is a free log retrieval operation binding the contract event 0xc818986045f05bb54c29580fdd0a99d4eb248598ef78586bff8979ee827c3185.
//
// Solidity: event TxHashes(uint256 indexed index, bytes32[] txHashes)
func (_CrisisControlRegistry *CrisisControlRegistryFilterer) FilterTxHashes(opts *bind.FilterOpts, index []*big.Int) (*CrisisControlRegistryTxHashesIterator, error) {

	var indexRule []interface{}
	for _, indexItem := range index {
		indexRule = append(indexRule, indexItem)
	}

	logs, sub, err := _CrisisControlRegistry.contract.FilterLogs(opts, "TxHashes", indexRule)
	if err != nil {
		return nil, err
	}
	return &CrisisControlRegistryTxHashesIterator{contract: _CrisisControlRegistry.contract, event: "TxHashes", logs: logs, sub: sub}, nil
}

// WatchTxHashes is a free log subscription operation binding the contract event 0xc818986045f05bb54c29580fdd0a99d4eb248598ef78586bff8979ee827c3185.
//
// Solidity: event TxHashes(uint256 indexed index, bytes32[] txHashes)
func (_CrisisControlRegistry *CrisisControlRegistryFilterer) WatchTxHashes(opts *bind.WatchOpts, sink chan<- *CrisisControlRegistryTxHashes, index []*big.Int) (event.Subscription, error) {

	var indexRule []interface{}
	for _, indexItem := range index {
		indexRule = append(indexRule, indexItem)
	}

	logs, sub, err := _CrisisControlRegistry.contract.WatchLogs(opts, "TxHashes", indexRule)
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(CrisisControlRegistryTxHashes)
				if err := _CrisisControlRegistry.contract.UnpackLog(event, "TxHashes", log); err != nil {
					return err
				}
				event.Raw = log

				select {
				case sink <- event:
				case err := <-sub.Err():
					return err
				case <-quit:
					return nil
				}
			case err := <-sub.Err():
				return err
			case <-quit:
				return nil
			}
		}
	}), nil
}

// ParseTxHashes is a log parse operation binding the contract event 0xc818986045f05bb54c29580fdd0a99d4eb248598ef78586bff8979ee827c3185.
//
// Solidity: event TxHashes(uint256 indexed index, bytes32[] txHashes)
func (_CrisisControlRegistry *CrisisControlRegistryFilterer) ParseTxHashes(log types.Log) (*CrisisControlRegistryTxHashes, error) {
	event := new(CrisisControlRegistryTxHashes)
	if err := _CrisisControlRegistry.contract.UnpackLog(event, "TxHashes", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
