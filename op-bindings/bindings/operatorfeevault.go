// Code generated - DO NOT EDIT.
// This file is a generated binding and any manual changes will be lost.

package bindings

import (
	"errors"
	"math/big"
	"strings"

	ethereum "github.com/zircuit-labs/l2-geth"
	"github.com/zircuit-labs/l2-geth/accounts/abi"
	"github.com/zircuit-labs/l2-geth/accounts/abi/bind"
	"github.com/zircuit-labs/l2-geth/common"
	"github.com/zircuit-labs/l2-geth/core/types"
	"github.com/zircuit-labs/l2-geth/event"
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

// OperatorFeeVaultMetaData contains all meta data concerning the OperatorFeeVault contract.
var OperatorFeeVaultMetaData = &bind.MetaData{
	ABI: "[{\"type\":\"constructor\",\"inputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"receive\",\"stateMutability\":\"payable\"},{\"type\":\"function\",\"name\":\"MIN_WITHDRAWAL_AMOUNT\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"RECIPIENT\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"address\",\"internalType\":\"address\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"WITHDRAWAL_NETWORK\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint8\",\"internalType\":\"enumFeeVault.WithdrawalNetwork\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"totalProcessed\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"uint256\",\"internalType\":\"uint256\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"version\",\"inputs\":[],\"outputs\":[{\"name\":\"\",\"type\":\"string\",\"internalType\":\"string\"}],\"stateMutability\":\"view\"},{\"type\":\"function\",\"name\":\"withdraw\",\"inputs\":[],\"outputs\":[],\"stateMutability\":\"nonpayable\"},{\"type\":\"event\",\"name\":\"Withdrawal\",\"inputs\":[{\"name\":\"value\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"to\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"from\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"}],\"anonymous\":false},{\"type\":\"event\",\"name\":\"Withdrawal\",\"inputs\":[{\"name\":\"value\",\"type\":\"uint256\",\"indexed\":false,\"internalType\":\"uint256\"},{\"name\":\"to\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"from\",\"type\":\"address\",\"indexed\":false,\"internalType\":\"address\"},{\"name\":\"withdrawalNetwork\",\"type\":\"uint8\",\"indexed\":false,\"internalType\":\"enumFeeVault.WithdrawalNetwork\"}],\"anonymous\":false}]",
	Bin: "0x60e060405234801561000f575f80fd5b5073420000000000000000000000000000000000001960a0525f608052600160c05260805160a05160c0516106dc61008b5f395f81816101300152818161029601526102d101525f8181607301528181610221015281816102740152818161030901526103d201525f8181610170015261019401526106dc5ff3fe608060405260043610610057575f3560e01c80630d9019e1146100625780633ccfd60b146100ab57806354fd4d50146100c157806384411d65146100fe578063d0e12f901461011f578063d3e5792b1461015f575f80fd5b3661005e57005b5f80fd5b34801561006d575f80fd5b506100957f000000000000000000000000000000000000000000000000000000000000000081565b6040516100a29190610451565b60405180910390f35b3480156100b6575f80fd5b506100bf610192565b005b3480156100cc575f80fd5b506100f1604051806040016040528060058152602001640312e302e360dc1b81525081565b6040516100a291906104b2565b348015610109575f80fd5b506101125f5481565b6040516100a291906104d0565b34801561012a575f80fd5b506101527f000000000000000000000000000000000000000000000000000000000000000081565b6040516100a29190610524565b34801561016a575f80fd5b506101127f000000000000000000000000000000000000000000000000000000000000000081565b7f00000000000000000000000000000000000000000000000000000000000000004710156101db5760405162461bcd60e51b81526004016101d290610532565b60405180910390fd5b5f479050805f808282546101ef91906105ba565b90915550506040517fc8a211cc64b6ed1b50595a9fcb1932b6d1e5a6e8ef15b60e5b1f988ea9086bba906102489083907f00000000000000000000000000000000000000000000000000000000000000009033906105cd565b60405180910390a17f38e04cbeb8c10f8f568618aa75be0f10b6729b8b4237743b4de20cbcde2839ee817f0000000000000000000000000000000000000000000000000000000000000000337f00000000000000000000000000000000000000000000000000000000000000006040516102c594939291906105fd565b60405180910390a160017f00000000000000000000000000000000000000000000000000000000000000006001811115610301576103016104de565b036103a2575f7f00000000000000000000000000000000000000000000000000000000000000006001600160a01b03168260405161033e9061063b565b5f6040518083038185875af1925050503d805f8114610378576040519150601f19603f3d011682016040523d82523d5f602084013e61037d565b606091505b505090508061039e5760405162461bcd60e51b81526004016101d290610642565b5050565b604080516020810182525f8152905163e11013dd60e01b81526010602160991b019163e11013dd9184916103fe917f0000000000000000000000000000000000000000000000000000000000000000916188b8916004016106a2565b5f604051808303818588803b158015610415575f80fd5b505af1158015610427573d5f803e3d5ffd5b50505050505b50565b5f6001600160a01b0382165b92915050565b61044b81610430565b82525050565b6020810161043c8284610442565b5f5b83811015610479578181015183820152602001610461565b50505f910152565b5f61048a825190565b8084526020840193506104a181856020860161045f565b601f01601f19169290920192915050565b602080825281016104c38184610481565b9392505050565b8061044b565b6020810161043c82846104ca565b634e487b7160e01b5f52602160045260245ffd5b6002811061042d5761042d6104de565b8061050c816104f2565b919050565b5f61043c82610502565b61044b81610511565b6020810161043c828461051b565b6020808252810161043c81604a81527f4665655661756c743a207769746864726177616c20616d6f756e74206d75737460208201527f2062652067726561746572207468616e206d696e696d756d20776974686472616040820152691dd85b08185b5bdd5b9d60b21b606082015260800190565b634e487b7160e01b5f52601160045260245ffd5b8082018082111561043c5761043c6105a6565b606081016105db82866104ca565b6105e86020830185610442565b6105f56040830184610442565b949350505050565b6080810161060b82876104ca565b6106186020830186610442565b6106256040830185610442565b610632606083018461051b565b95945050505050565b5f8161043c565b6020808252810161043c81603081527f4665655661756c743a206661696c656420746f2073656e642045544820746f2060208201526f130c88199959481c9958da5c1a595b9d60821b604082015260600190565b63ffffffff811661044b565b606081016106b08286610442565b6106bd6020830185610696565b8181036040830152610632818461048156fea164736f6c6343000814000a",
}

// OperatorFeeVaultABI is the input ABI used to generate the binding from.
// Deprecated: Use OperatorFeeVaultMetaData.ABI instead.
var OperatorFeeVaultABI = OperatorFeeVaultMetaData.ABI

// OperatorFeeVaultBin is the compiled bytecode used for deploying new contracts.
// Deprecated: Use OperatorFeeVaultMetaData.Bin instead.
var OperatorFeeVaultBin = OperatorFeeVaultMetaData.Bin

// DeployOperatorFeeVault deploys a new Ethereum contract, binding an instance of OperatorFeeVault to it.
func DeployOperatorFeeVault(auth *bind.TransactOpts, backend bind.ContractBackend) (common.Address, *types.Transaction, *OperatorFeeVault, error) {
	parsed, err := OperatorFeeVaultMetaData.GetAbi()
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	if parsed == nil {
		return common.Address{}, nil, nil, errors.New("GetABI returned nil")
	}

	address, tx, contract, err := bind.DeployContract(auth, *parsed, common.FromHex(OperatorFeeVaultBin), backend)
	if err != nil {
		return common.Address{}, nil, nil, err
	}
	return address, tx, &OperatorFeeVault{OperatorFeeVaultCaller: OperatorFeeVaultCaller{contract: contract}, OperatorFeeVaultTransactor: OperatorFeeVaultTransactor{contract: contract}, OperatorFeeVaultFilterer: OperatorFeeVaultFilterer{contract: contract}}, nil
}

// OperatorFeeVault is an auto generated Go binding around an Ethereum contract.
type OperatorFeeVault struct {
	OperatorFeeVaultCaller     // Read-only binding to the contract
	OperatorFeeVaultTransactor // Write-only binding to the contract
	OperatorFeeVaultFilterer   // Log filterer for contract events
}

// OperatorFeeVaultCaller is an auto generated read-only Go binding around an Ethereum contract.
type OperatorFeeVaultCaller struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// OperatorFeeVaultTransactor is an auto generated write-only Go binding around an Ethereum contract.
type OperatorFeeVaultTransactor struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// OperatorFeeVaultFilterer is an auto generated log filtering Go binding around an Ethereum contract events.
type OperatorFeeVaultFilterer struct {
	contract *bind.BoundContract // Generic contract wrapper for the low level calls
}

// OperatorFeeVaultSession is an auto generated Go binding around an Ethereum contract,
// with pre-set call and transact options.
type OperatorFeeVaultSession struct {
	Contract     *OperatorFeeVault // Generic contract binding to set the session for
	CallOpts     bind.CallOpts     // Call options to use throughout this session
	TransactOpts bind.TransactOpts // Transaction auth options to use throughout this session
}

// OperatorFeeVaultCallerSession is an auto generated read-only Go binding around an Ethereum contract,
// with pre-set call options.
type OperatorFeeVaultCallerSession struct {
	Contract *OperatorFeeVaultCaller // Generic contract caller binding to set the session for
	CallOpts bind.CallOpts           // Call options to use throughout this session
}

// OperatorFeeVaultTransactorSession is an auto generated write-only Go binding around an Ethereum contract,
// with pre-set transact options.
type OperatorFeeVaultTransactorSession struct {
	Contract     *OperatorFeeVaultTransactor // Generic contract transactor binding to set the session for
	TransactOpts bind.TransactOpts           // Transaction auth options to use throughout this session
}

// OperatorFeeVaultRaw is an auto generated low-level Go binding around an Ethereum contract.
type OperatorFeeVaultRaw struct {
	Contract *OperatorFeeVault // Generic contract binding to access the raw methods on
}

// OperatorFeeVaultCallerRaw is an auto generated low-level read-only Go binding around an Ethereum contract.
type OperatorFeeVaultCallerRaw struct {
	Contract *OperatorFeeVaultCaller // Generic read-only contract binding to access the raw methods on
}

// OperatorFeeVaultTransactorRaw is an auto generated low-level write-only Go binding around an Ethereum contract.
type OperatorFeeVaultTransactorRaw struct {
	Contract *OperatorFeeVaultTransactor // Generic write-only contract binding to access the raw methods on
}

// NewOperatorFeeVault creates a new instance of OperatorFeeVault, bound to a specific deployed contract.
func NewOperatorFeeVault(address common.Address, backend bind.ContractBackend) (*OperatorFeeVault, error) {
	contract, err := bindOperatorFeeVault(address, backend, backend, backend)
	if err != nil {
		return nil, err
	}
	return &OperatorFeeVault{OperatorFeeVaultCaller: OperatorFeeVaultCaller{contract: contract}, OperatorFeeVaultTransactor: OperatorFeeVaultTransactor{contract: contract}, OperatorFeeVaultFilterer: OperatorFeeVaultFilterer{contract: contract}}, nil
}

// NewOperatorFeeVaultCaller creates a new read-only instance of OperatorFeeVault, bound to a specific deployed contract.
func NewOperatorFeeVaultCaller(address common.Address, caller bind.ContractCaller) (*OperatorFeeVaultCaller, error) {
	contract, err := bindOperatorFeeVault(address, caller, nil, nil)
	if err != nil {
		return nil, err
	}
	return &OperatorFeeVaultCaller{contract: contract}, nil
}

// NewOperatorFeeVaultTransactor creates a new write-only instance of OperatorFeeVault, bound to a specific deployed contract.
func NewOperatorFeeVaultTransactor(address common.Address, transactor bind.ContractTransactor) (*OperatorFeeVaultTransactor, error) {
	contract, err := bindOperatorFeeVault(address, nil, transactor, nil)
	if err != nil {
		return nil, err
	}
	return &OperatorFeeVaultTransactor{contract: contract}, nil
}

// NewOperatorFeeVaultFilterer creates a new log filterer instance of OperatorFeeVault, bound to a specific deployed contract.
func NewOperatorFeeVaultFilterer(address common.Address, filterer bind.ContractFilterer) (*OperatorFeeVaultFilterer, error) {
	contract, err := bindOperatorFeeVault(address, nil, nil, filterer)
	if err != nil {
		return nil, err
	}
	return &OperatorFeeVaultFilterer{contract: contract}, nil
}

// bindOperatorFeeVault binds a generic wrapper to an already deployed contract.
func bindOperatorFeeVault(address common.Address, caller bind.ContractCaller, transactor bind.ContractTransactor, filterer bind.ContractFilterer) (*bind.BoundContract, error) {
	parsed, err := OperatorFeeVaultMetaData.GetAbi()
	if err != nil {
		return nil, err
	}
	return bind.NewBoundContract(address, *parsed, caller, transactor, filterer), nil
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_OperatorFeeVault *OperatorFeeVaultRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _OperatorFeeVault.Contract.OperatorFeeVaultCaller.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_OperatorFeeVault *OperatorFeeVaultRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _OperatorFeeVault.Contract.OperatorFeeVaultTransactor.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_OperatorFeeVault *OperatorFeeVaultRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _OperatorFeeVault.Contract.OperatorFeeVaultTransactor.contract.Transact(opts, method, params...)
}

// Call invokes the (constant) contract method with params as input values and
// sets the output to result. The result type might be a single field for simple
// returns, a slice of interfaces for anonymous returns and a struct for named
// returns.
func (_OperatorFeeVault *OperatorFeeVaultCallerRaw) Call(opts *bind.CallOpts, result *[]interface{}, method string, params ...interface{}) error {
	return _OperatorFeeVault.Contract.contract.Call(opts, result, method, params...)
}

// Transfer initiates a plain transaction to move funds to the contract, calling
// its default method if one is available.
func (_OperatorFeeVault *OperatorFeeVaultTransactorRaw) Transfer(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _OperatorFeeVault.Contract.contract.Transfer(opts)
}

// Transact invokes the (paid) contract method with params as input values.
func (_OperatorFeeVault *OperatorFeeVaultTransactorRaw) Transact(opts *bind.TransactOpts, method string, params ...interface{}) (*types.Transaction, error) {
	return _OperatorFeeVault.Contract.contract.Transact(opts, method, params...)
}

// MINWITHDRAWALAMOUNT is a free data retrieval call binding the contract method 0xd3e5792b.
//
// Solidity: function MIN_WITHDRAWAL_AMOUNT() view returns(uint256)
func (_OperatorFeeVault *OperatorFeeVaultCaller) MINWITHDRAWALAMOUNT(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _OperatorFeeVault.contract.Call(opts, &out, "MIN_WITHDRAWAL_AMOUNT")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// MINWITHDRAWALAMOUNT is a free data retrieval call binding the contract method 0xd3e5792b.
//
// Solidity: function MIN_WITHDRAWAL_AMOUNT() view returns(uint256)
func (_OperatorFeeVault *OperatorFeeVaultSession) MINWITHDRAWALAMOUNT() (*big.Int, error) {
	return _OperatorFeeVault.Contract.MINWITHDRAWALAMOUNT(&_OperatorFeeVault.CallOpts)
}

// MINWITHDRAWALAMOUNT is a free data retrieval call binding the contract method 0xd3e5792b.
//
// Solidity: function MIN_WITHDRAWAL_AMOUNT() view returns(uint256)
func (_OperatorFeeVault *OperatorFeeVaultCallerSession) MINWITHDRAWALAMOUNT() (*big.Int, error) {
	return _OperatorFeeVault.Contract.MINWITHDRAWALAMOUNT(&_OperatorFeeVault.CallOpts)
}

// RECIPIENT is a free data retrieval call binding the contract method 0x0d9019e1.
//
// Solidity: function RECIPIENT() view returns(address)
func (_OperatorFeeVault *OperatorFeeVaultCaller) RECIPIENT(opts *bind.CallOpts) (common.Address, error) {
	var out []interface{}
	err := _OperatorFeeVault.contract.Call(opts, &out, "RECIPIENT")

	if err != nil {
		return *new(common.Address), err
	}

	out0 := *abi.ConvertType(out[0], new(common.Address)).(*common.Address)

	return out0, err

}

// RECIPIENT is a free data retrieval call binding the contract method 0x0d9019e1.
//
// Solidity: function RECIPIENT() view returns(address)
func (_OperatorFeeVault *OperatorFeeVaultSession) RECIPIENT() (common.Address, error) {
	return _OperatorFeeVault.Contract.RECIPIENT(&_OperatorFeeVault.CallOpts)
}

// RECIPIENT is a free data retrieval call binding the contract method 0x0d9019e1.
//
// Solidity: function RECIPIENT() view returns(address)
func (_OperatorFeeVault *OperatorFeeVaultCallerSession) RECIPIENT() (common.Address, error) {
	return _OperatorFeeVault.Contract.RECIPIENT(&_OperatorFeeVault.CallOpts)
}

// WITHDRAWALNETWORK is a free data retrieval call binding the contract method 0xd0e12f90.
//
// Solidity: function WITHDRAWAL_NETWORK() view returns(uint8)
func (_OperatorFeeVault *OperatorFeeVaultCaller) WITHDRAWALNETWORK(opts *bind.CallOpts) (uint8, error) {
	var out []interface{}
	err := _OperatorFeeVault.contract.Call(opts, &out, "WITHDRAWAL_NETWORK")

	if err != nil {
		return *new(uint8), err
	}

	out0 := *abi.ConvertType(out[0], new(uint8)).(*uint8)

	return out0, err

}

// WITHDRAWALNETWORK is a free data retrieval call binding the contract method 0xd0e12f90.
//
// Solidity: function WITHDRAWAL_NETWORK() view returns(uint8)
func (_OperatorFeeVault *OperatorFeeVaultSession) WITHDRAWALNETWORK() (uint8, error) {
	return _OperatorFeeVault.Contract.WITHDRAWALNETWORK(&_OperatorFeeVault.CallOpts)
}

// WITHDRAWALNETWORK is a free data retrieval call binding the contract method 0xd0e12f90.
//
// Solidity: function WITHDRAWAL_NETWORK() view returns(uint8)
func (_OperatorFeeVault *OperatorFeeVaultCallerSession) WITHDRAWALNETWORK() (uint8, error) {
	return _OperatorFeeVault.Contract.WITHDRAWALNETWORK(&_OperatorFeeVault.CallOpts)
}

// TotalProcessed is a free data retrieval call binding the contract method 0x84411d65.
//
// Solidity: function totalProcessed() view returns(uint256)
func (_OperatorFeeVault *OperatorFeeVaultCaller) TotalProcessed(opts *bind.CallOpts) (*big.Int, error) {
	var out []interface{}
	err := _OperatorFeeVault.contract.Call(opts, &out, "totalProcessed")

	if err != nil {
		return *new(*big.Int), err
	}

	out0 := *abi.ConvertType(out[0], new(*big.Int)).(**big.Int)

	return out0, err

}

// TotalProcessed is a free data retrieval call binding the contract method 0x84411d65.
//
// Solidity: function totalProcessed() view returns(uint256)
func (_OperatorFeeVault *OperatorFeeVaultSession) TotalProcessed() (*big.Int, error) {
	return _OperatorFeeVault.Contract.TotalProcessed(&_OperatorFeeVault.CallOpts)
}

// TotalProcessed is a free data retrieval call binding the contract method 0x84411d65.
//
// Solidity: function totalProcessed() view returns(uint256)
func (_OperatorFeeVault *OperatorFeeVaultCallerSession) TotalProcessed() (*big.Int, error) {
	return _OperatorFeeVault.Contract.TotalProcessed(&_OperatorFeeVault.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() view returns(string)
func (_OperatorFeeVault *OperatorFeeVaultCaller) Version(opts *bind.CallOpts) (string, error) {
	var out []interface{}
	err := _OperatorFeeVault.contract.Call(opts, &out, "version")

	if err != nil {
		return *new(string), err
	}

	out0 := *abi.ConvertType(out[0], new(string)).(*string)

	return out0, err

}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() view returns(string)
func (_OperatorFeeVault *OperatorFeeVaultSession) Version() (string, error) {
	return _OperatorFeeVault.Contract.Version(&_OperatorFeeVault.CallOpts)
}

// Version is a free data retrieval call binding the contract method 0x54fd4d50.
//
// Solidity: function version() view returns(string)
func (_OperatorFeeVault *OperatorFeeVaultCallerSession) Version() (string, error) {
	return _OperatorFeeVault.Contract.Version(&_OperatorFeeVault.CallOpts)
}

// Withdraw is a paid mutator transaction binding the contract method 0x3ccfd60b.
//
// Solidity: function withdraw() returns()
func (_OperatorFeeVault *OperatorFeeVaultTransactor) Withdraw(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _OperatorFeeVault.contract.Transact(opts, "withdraw")
}

// Withdraw is a paid mutator transaction binding the contract method 0x3ccfd60b.
//
// Solidity: function withdraw() returns()
func (_OperatorFeeVault *OperatorFeeVaultSession) Withdraw() (*types.Transaction, error) {
	return _OperatorFeeVault.Contract.Withdraw(&_OperatorFeeVault.TransactOpts)
}

// Withdraw is a paid mutator transaction binding the contract method 0x3ccfd60b.
//
// Solidity: function withdraw() returns()
func (_OperatorFeeVault *OperatorFeeVaultTransactorSession) Withdraw() (*types.Transaction, error) {
	return _OperatorFeeVault.Contract.Withdraw(&_OperatorFeeVault.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_OperatorFeeVault *OperatorFeeVaultTransactor) Receive(opts *bind.TransactOpts) (*types.Transaction, error) {
	return _OperatorFeeVault.contract.RawTransact(opts, nil) // calldata is disallowed for receive function
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_OperatorFeeVault *OperatorFeeVaultSession) Receive() (*types.Transaction, error) {
	return _OperatorFeeVault.Contract.Receive(&_OperatorFeeVault.TransactOpts)
}

// Receive is a paid mutator transaction binding the contract receive function.
//
// Solidity: receive() payable returns()
func (_OperatorFeeVault *OperatorFeeVaultTransactorSession) Receive() (*types.Transaction, error) {
	return _OperatorFeeVault.Contract.Receive(&_OperatorFeeVault.TransactOpts)
}

// OperatorFeeVaultWithdrawalIterator is returned from FilterWithdrawal and is used to iterate over the raw logs and unpacked data for Withdrawal events raised by the OperatorFeeVault contract.
type OperatorFeeVaultWithdrawalIterator struct {
	Event *OperatorFeeVaultWithdrawal // Event containing the contract specifics and raw log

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
func (it *OperatorFeeVaultWithdrawalIterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OperatorFeeVaultWithdrawal)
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
		it.Event = new(OperatorFeeVaultWithdrawal)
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
func (it *OperatorFeeVaultWithdrawalIterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OperatorFeeVaultWithdrawalIterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OperatorFeeVaultWithdrawal represents a Withdrawal event raised by the OperatorFeeVault contract.
type OperatorFeeVaultWithdrawal struct {
	Value *big.Int
	To    common.Address
	From  common.Address
	Raw   types.Log // Blockchain specific contextual infos
}

// FilterWithdrawal is a free log retrieval operation binding the contract event 0xc8a211cc64b6ed1b50595a9fcb1932b6d1e5a6e8ef15b60e5b1f988ea9086bba.
//
// Solidity: event Withdrawal(uint256 value, address to, address from)
func (_OperatorFeeVault *OperatorFeeVaultFilterer) FilterWithdrawal(opts *bind.FilterOpts) (*OperatorFeeVaultWithdrawalIterator, error) {

	logs, sub, err := _OperatorFeeVault.contract.FilterLogs(opts, "Withdrawal")
	if err != nil {
		return nil, err
	}
	return &OperatorFeeVaultWithdrawalIterator{contract: _OperatorFeeVault.contract, event: "Withdrawal", logs: logs, sub: sub}, nil
}

// WatchWithdrawal is a free log subscription operation binding the contract event 0xc8a211cc64b6ed1b50595a9fcb1932b6d1e5a6e8ef15b60e5b1f988ea9086bba.
//
// Solidity: event Withdrawal(uint256 value, address to, address from)
func (_OperatorFeeVault *OperatorFeeVaultFilterer) WatchWithdrawal(opts *bind.WatchOpts, sink chan<- *OperatorFeeVaultWithdrawal) (event.Subscription, error) {

	logs, sub, err := _OperatorFeeVault.contract.WatchLogs(opts, "Withdrawal")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OperatorFeeVaultWithdrawal)
				if err := _OperatorFeeVault.contract.UnpackLog(event, "Withdrawal", log); err != nil {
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

// ParseWithdrawal is a log parse operation binding the contract event 0xc8a211cc64b6ed1b50595a9fcb1932b6d1e5a6e8ef15b60e5b1f988ea9086bba.
//
// Solidity: event Withdrawal(uint256 value, address to, address from)
func (_OperatorFeeVault *OperatorFeeVaultFilterer) ParseWithdrawal(log types.Log) (*OperatorFeeVaultWithdrawal, error) {
	event := new(OperatorFeeVaultWithdrawal)
	if err := _OperatorFeeVault.contract.UnpackLog(event, "Withdrawal", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}

// OperatorFeeVaultWithdrawal0Iterator is returned from FilterWithdrawal0 and is used to iterate over the raw logs and unpacked data for Withdrawal0 events raised by the OperatorFeeVault contract.
type OperatorFeeVaultWithdrawal0Iterator struct {
	Event *OperatorFeeVaultWithdrawal0 // Event containing the contract specifics and raw log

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
func (it *OperatorFeeVaultWithdrawal0Iterator) Next() bool {
	// If the iterator failed, stop iterating
	if it.fail != nil {
		return false
	}
	// If the iterator completed, deliver directly whatever's available
	if it.done {
		select {
		case log := <-it.logs:
			it.Event = new(OperatorFeeVaultWithdrawal0)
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
		it.Event = new(OperatorFeeVaultWithdrawal0)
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
func (it *OperatorFeeVaultWithdrawal0Iterator) Error() error {
	return it.fail
}

// Close terminates the iteration process, releasing any pending underlying
// resources.
func (it *OperatorFeeVaultWithdrawal0Iterator) Close() error {
	it.sub.Unsubscribe()
	return nil
}

// OperatorFeeVaultWithdrawal0 represents a Withdrawal0 event raised by the OperatorFeeVault contract.
type OperatorFeeVaultWithdrawal0 struct {
	Value             *big.Int
	To                common.Address
	From              common.Address
	WithdrawalNetwork uint8
	Raw               types.Log // Blockchain specific contextual infos
}

// FilterWithdrawal0 is a free log retrieval operation binding the contract event 0x38e04cbeb8c10f8f568618aa75be0f10b6729b8b4237743b4de20cbcde2839ee.
//
// Solidity: event Withdrawal(uint256 value, address to, address from, uint8 withdrawalNetwork)
func (_OperatorFeeVault *OperatorFeeVaultFilterer) FilterWithdrawal0(opts *bind.FilterOpts) (*OperatorFeeVaultWithdrawal0Iterator, error) {

	logs, sub, err := _OperatorFeeVault.contract.FilterLogs(opts, "Withdrawal0")
	if err != nil {
		return nil, err
	}
	return &OperatorFeeVaultWithdrawal0Iterator{contract: _OperatorFeeVault.contract, event: "Withdrawal0", logs: logs, sub: sub}, nil
}

// WatchWithdrawal0 is a free log subscription operation binding the contract event 0x38e04cbeb8c10f8f568618aa75be0f10b6729b8b4237743b4de20cbcde2839ee.
//
// Solidity: event Withdrawal(uint256 value, address to, address from, uint8 withdrawalNetwork)
func (_OperatorFeeVault *OperatorFeeVaultFilterer) WatchWithdrawal0(opts *bind.WatchOpts, sink chan<- *OperatorFeeVaultWithdrawal0) (event.Subscription, error) {

	logs, sub, err := _OperatorFeeVault.contract.WatchLogs(opts, "Withdrawal0")
	if err != nil {
		return nil, err
	}
	return event.NewSubscription(func(quit <-chan struct{}) error {
		defer sub.Unsubscribe()
		for {
			select {
			case log := <-logs:
				// New log arrived, parse the event and forward to the user
				event := new(OperatorFeeVaultWithdrawal0)
				if err := _OperatorFeeVault.contract.UnpackLog(event, "Withdrawal0", log); err != nil {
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

// ParseWithdrawal0 is a log parse operation binding the contract event 0x38e04cbeb8c10f8f568618aa75be0f10b6729b8b4237743b4de20cbcde2839ee.
//
// Solidity: event Withdrawal(uint256 value, address to, address from, uint8 withdrawalNetwork)
func (_OperatorFeeVault *OperatorFeeVaultFilterer) ParseWithdrawal0(log types.Log) (*OperatorFeeVaultWithdrawal0, error) {
	event := new(OperatorFeeVaultWithdrawal0)
	if err := _OperatorFeeVault.contract.UnpackLog(event, "Withdrawal0", log); err != nil {
		return nil, err
	}
	event.Raw = log
	return event, nil
}
