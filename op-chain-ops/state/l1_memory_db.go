package state

import (
	"bytes"
	"fmt"
	"math/big"
	"slices"
	"sync"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/core"
	"github.com/ethereum/go-ethereum/core/state"
	"github.com/ethereum/go-ethereum/core/stateless"
	"github.com/ethereum/go-ethereum/core/tracing"
	"github.com/ethereum/go-ethereum/core/types"
	"github.com/ethereum/go-ethereum/core/vm"
	"github.com/ethereum/go-ethereum/crypto"
	"github.com/ethereum/go-ethereum/params"
	"github.com/ethereum/go-ethereum/trie/utils"
	"github.com/holiman/uint256"
)

var _ vm.StateDB = (*L1MemoryStateDB)(nil)

var (
	l1emptyCodeHash = crypto.Keccak256(nil)
	l1zeroAddr      = common.Address{}
)

// L1MemoryStateDB implements geth's StateDB interface
// but operates on a core.Genesis so that a genesis.json
// can easily be created.
type L1MemoryStateDB struct {
	rw      sync.RWMutex
	genesis *core.Genesis
}

// GetPoseidonCodeHash implements vm.StateDB.
func (db *L1MemoryStateDB) GetPoseidonCodeHash(common.Address) common.Hash {
	panic("unimplemented")
}

// GetKeccakCodeHash implements vm.StateDB.
func (db *L1MemoryStateDB) GetKeccakCodeHash(add common.Address) common.Hash {
	return db.GetCodeHash(add)
}

func NewL1MemoryStateDB(genesis *core.Genesis) *L1MemoryStateDB {
	if genesis == nil {
		genesis = core.DeveloperGenesisBlock(15_000_000, &l1zeroAddr)
	}

	return &L1MemoryStateDB{
		genesis: genesis,
		rw:      sync.RWMutex{},
	}
}

// Genesis is a getter for the underlying core.Genesis
func (db *L1MemoryStateDB) Genesis() *core.Genesis {
	return db.genesis
}

// GetAccount is a getter for a core.GenesisAccount found in
// the core.Genesis
func (db *L1MemoryStateDB) GetAccount(addr common.Address) *core.GenesisAccount {
	db.rw.RLock()
	defer db.rw.RUnlock()

	account, ok := db.genesis.Alloc[addr]
	if !ok {
		return nil
	}
	return &account
}

// StateDB interface implemented below

func (db *L1MemoryStateDB) CreateAccount(addr common.Address) {
	db.rw.Lock()
	defer db.rw.Unlock()

	db.createAccount(addr)
}

func (db *L1MemoryStateDB) createAccount(addr common.Address) {
	if _, ok := db.genesis.Alloc[addr]; !ok {
		db.genesis.Alloc[addr] = core.GenesisAccount{
			Code:    []byte{},
			Storage: make(map[common.Hash]common.Hash),
			Balance: big.NewInt(0),
			Nonce:   0,
		}
	}
}

func (db *L1MemoryStateDB) SubBalance(addr common.Address, amount *uint256.Int, reason tracing.BalanceChangeReason) uint256.Int {
	db.rw.Lock()
	defer db.rw.Unlock()

	account, ok := db.genesis.Alloc[addr]
	if !ok {
		panic(fmt.Sprintf("%s not in state", addr))
	}
	if account.Balance.Sign() == 0 {
		return *uint256.NewInt(0)
	}
	prev := account.Balance
	account.Balance.Sub(account.Balance, amount.ToBig())
	db.genesis.Alloc[addr] = account
	prevBalance := new(uint256.Int)
	prevBalance.SetFromBig(prev)
	return *prevBalance
}

// AddBalance adds amount to s's balance.
// It is used to add funds to the destination account of a transfer.
// returns the previous balance
func (db *L1MemoryStateDB) AddBalance(addr common.Address, amount *uint256.Int, reason tracing.BalanceChangeReason) uint256.Int {
	db.rw.Lock()
	defer db.rw.Unlock()

	account, ok := db.genesis.Alloc[addr]
	if !ok {
		panic(fmt.Sprintf("%s not in state", addr))
	}
	prev := account.Balance
	account.Balance.Add(account.Balance, amount.ToBig())
	db.genesis.Alloc[addr] = account
	prevBalance := new(uint256.Int)
	prevBalance.SetFromBig(prev)
	return *prevBalance
}

func (db *L1MemoryStateDB) GetBalance(addr common.Address) *uint256.Int {
	db.rw.RLock()
	defer db.rw.RUnlock()

	account, ok := db.genesis.Alloc[addr]
	if !ok {
		return common.U2560
	}
	return uint256.MustFromBig(account.Balance)
}

func (db *L1MemoryStateDB) GetNonce(addr common.Address) uint64 {
	db.rw.RLock()
	defer db.rw.RUnlock()

	account, ok := db.genesis.Alloc[addr]
	if !ok {
		return 0
	}
	return account.Nonce
}

func (db *L1MemoryStateDB) SetNonce(addr common.Address, value uint64, reason tracing.NonceChangeReason) {
	db.rw.Lock()
	defer db.rw.Unlock()

	account, ok := db.genesis.Alloc[addr]
	if !ok {
		return
	}
	account.Nonce = value
	db.genesis.Alloc[addr] = account
}

func (db *L1MemoryStateDB) GetCodeHash(addr common.Address) common.Hash {
	db.rw.RLock()
	defer db.rw.RUnlock()

	account, ok := db.genesis.Alloc[addr]
	if !ok {
		return common.Hash{}
	}
	if len(account.Code) == 0 {
		return common.BytesToHash(l1emptyCodeHash)
	}
	return common.BytesToHash(crypto.Keccak256(account.Code))
}

func (db *L1MemoryStateDB) GetCode(addr common.Address) []byte {
	db.rw.RLock()
	defer db.rw.RUnlock()

	account, ok := db.genesis.Alloc[addr]
	if !ok {
		return nil
	}
	if bytes.Equal(crypto.Keccak256(account.Code), l1emptyCodeHash) {
		return nil
	}
	return account.Code
}

func (db *L1MemoryStateDB) SetCode(addr common.Address, code []byte, reason tracing.CodeChangeReason) []byte {
	db.rw.Lock()
	defer db.rw.Unlock()

	db.createAccount(addr)
	account, ok := db.genesis.Alloc[addr]
	prev := slices.Clone(account.Code)
	if !ok {
		return nil
	}
	account.Code = code
	db.genesis.Alloc[addr] = account
	return prev
}

func (db *L1MemoryStateDB) GetCodeSize(addr common.Address) int {
	db.rw.RLock()
	defer db.rw.RUnlock()

	account, ok := db.genesis.Alloc[addr]
	if !ok {
		return 0
	}
	if bytes.Equal(crypto.Keccak256(account.Code), l1emptyCodeHash) {
		return 0
	}
	return len(account.Code)
}

func (db *L1MemoryStateDB) AddRefund(uint64) {
	panic("AddRefund unimplemented")
}

func (db *L1MemoryStateDB) SubRefund(uint64) {
	panic("SubRefund unimplemented")
}

func (db *L1MemoryStateDB) GetRefund() uint64 {
	panic("GetRefund unimplemented")
}

func (db *L1MemoryStateDB) GetCommittedState(common.Address, common.Hash) common.Hash {
	panic("GetCommittedState unimplemented")
}

func (db *L1MemoryStateDB) GetStateAndCommittedState(addr common.Address, key common.Hash) (state, committed common.Hash) {
	panic("GetStateAndCommittedState unimplemented")
}

func (db *L1MemoryStateDB) GetState(addr common.Address, key common.Hash) common.Hash {
	db.rw.RLock()
	defer db.rw.RUnlock()

	account, ok := db.genesis.Alloc[addr]
	if !ok {
		return common.Hash{}
	}
	return account.Storage[key]
}

// SetState updates a value in account storage.
// It returns the previous value
func (db *L1MemoryStateDB) SetState(addr common.Address, key, value common.Hash) common.Hash {
	db.rw.Lock()
	defer db.rw.Unlock()

	account, ok := db.genesis.Alloc[addr]
	if !ok {
		panic(fmt.Sprintf("%s not in state", addr))
	}
	prev := account.Storage[key]
	account.Storage[key] = value
	db.genesis.Alloc[addr] = account
	return prev
}

func (db *L1MemoryStateDB) DeleteState(addr common.Address, key common.Hash) {
	db.rw.Lock()
	defer db.rw.Unlock()

	account, ok := db.genesis.Alloc[addr]
	if !ok {
		panic(fmt.Sprintf("%s not in state", addr))
	}
	delete(account.Storage, key)
	db.genesis.Alloc[addr] = account
}

func (db *L1MemoryStateDB) SelfDestruct(common.Address) uint256.Int {
	panic("SelfDestruct unimplemented")
}

func (db *L1MemoryStateDB) HasSelfDestructed(common.Address) bool {
	panic("HasSelfDestructed unimplemented")
}

func (db *L1MemoryStateDB) Selfdestruct6780(common.Address) {
	panic("Selfdestruct6780 unimplemented")
}

// Exist reports whether the given account exists in state.
// Notably this should also return true for suicided accounts.
func (db *L1MemoryStateDB) Exist(addr common.Address) bool {
	db.rw.RLock()
	defer db.rw.RUnlock()

	_, ok := db.genesis.Alloc[addr]
	return ok
}

// Empty returns whether the given account is empty. Empty
// is defined according to EIP161 (balance = nonce = code = 0).
func (db *L1MemoryStateDB) Empty(addr common.Address) bool {
	db.rw.RLock()
	defer db.rw.RUnlock()

	account, ok := db.genesis.Alloc[addr]
	isZeroNonce := account.Nonce == 0
	isZeroValue := account.Balance.Sign() == 0
	isEmptyCode := bytes.Equal(crypto.Keccak256(account.Code), l1emptyCodeHash)

	return ok || (isZeroNonce && isZeroValue && isEmptyCode)
}

func (db *L1MemoryStateDB) PrepareAccessList(sender common.Address, dest *common.Address, precompiles []common.Address, txAccesses types.AccessList) {
	panic("PrepareAccessList unimplemented")
}

func (db *L1MemoryStateDB) AddressInAccessList(addr common.Address) bool {
	panic("AddressInAccessList unimplemented")
}

func (db *L1MemoryStateDB) SlotInAccessList(addr common.Address, slot common.Hash) (addressOk, slotOk bool) {
	panic("SlotInAccessList unimplemented")
}

// AddAddressToAccessList adds the given address to the access list. This operation is safe to perform
// even if the feature/fork is not active yet
func (db *L1MemoryStateDB) AddAddressToAccessList(addr common.Address) {
	panic("AddAddressToAccessList unimplemented")
}

// AddSlotToAccessList adds the given (address,slot) to the access list. This operation is safe to perform
// even if the feature/fork is not active yet
func (db *L1MemoryStateDB) AddSlotToAccessList(addr common.Address, slot common.Hash) {
	panic("AddSlotToAccessList unimplemented")
}

func (db *L1MemoryStateDB) RevertToSnapshot(int) {
	panic("RevertToSnapshot unimplemented")
}

func (db *L1MemoryStateDB) Snapshot() int {
	panic("Snapshot unimplemented")
}

func (db *L1MemoryStateDB) AddLog(*types.Log) {
	panic("AddLog unimplemented")
}

func (db *L1MemoryStateDB) AddPreimage(common.Hash, []byte) {
	panic("AddPreimage unimplemented")
}

func (db *L1MemoryStateDB) ForEachStorage(addr common.Address, cb func(common.Hash, common.Hash) bool) error {
	db.rw.RLock()
	defer db.rw.RUnlock()

	account, ok := db.genesis.Alloc[addr]
	if !ok {
		return nil
	}
	for key, value := range account.Storage {
		if !cb(key, value) {
			return nil
		}
	}
	return nil
}

func (db *L1MemoryStateDB) GetTransientState(addr common.Address, key common.Hash) common.Hash {
	panic("transient state is unsupported")
}

func (db *L1MemoryStateDB) SetTransientState(addr common.Address, key, value common.Hash) {
	panic("transient state is unsupported")
}

func (db *L1MemoryStateDB) Prepare(rules params.Rules, sender, coinbase common.Address, dest *common.Address, precompiles []common.Address, txAccesses types.AccessList) {
	// no-op, no transient state to prepare, nor any access-list to set/prepare
}

func (db *L1MemoryStateDB) CreateContract(common.Address) {
	panic("transient state is unsupported")
}

func (db *L1MemoryStateDB) Finalise(bool) {
	panic("transient state is unsupported")
}

func (db *L1MemoryStateDB) GetStorageRoot(addr common.Address) common.Hash {
	panic("transient state is unsupported")
}

func (db *L1MemoryStateDB) PointCache() *utils.PointCache {
	panic("transient state is unsupported")
}

func (db *L1MemoryStateDB) SelfDestruct6780(common.Address) (uint256.Int, bool) {
	panic("transient state is unsupported")
}

func (db *L1MemoryStateDB) Witness() *stateless.Witness {
	panic("transient state is unsupported")
}

func (db *L1MemoryStateDB) AccessEvents() *state.AccessEvents {
	panic("transient state is unsupported")
}
