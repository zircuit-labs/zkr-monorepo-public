// SPDX-License-Identifier: MIT

/// @notice the original idea is by Scroll
/// https://github.com/scroll-tech/scroll-contracts/blob/2ac4f3f7e090d7127db4b13b3627cb3ce2d762bc/src/L2/predeploys/L2MessageQueue.sol

pragma solidity 0.8.20;

import { Types } from "src/libraries/Types.sol";
import { Hashing } from "src/libraries/Hashing.sol";
import { Encoding } from "src/libraries/Encoding.sol";
import { Predeploys } from "src/libraries/Predeploys.sol";
import { Burn } from "src/libraries/Burn.sol";
import { ISemver } from "src/universal/ISemver.sol";
import { Encoding } from "src/libraries/Encoding.sol";
import { AccessControlPausable } from "src/universal/AccessControlPausable.sol";
import { Initializable } from "@openzeppelin/contracts/proxy/utils/Initializable.sol";

/// @custom:proxied
/// @custom:predeploy 0x4200000000000000000000000000000000000016
/// @title L2ToL1MessagePasser
/// @notice The L2ToL1MessagePasser is a dedicated contract where messages that are being sent from
///         L2 to L1 can be stored. The storage root of this contract is pulled up to the top level
///         of the L2 output to reduce the cost of proving the existence of sent messages.
/// @dev    New withdrawals include an append-only Merkle tree implementation.
///         It retains only two "paths" of the tree along with its root.
///         Its primary function is to update the tree root by appending a new leaf.
///         The full set of leaves is not stored; only the root and the paths are maintained.
contract L2ToL1MessagePasser is Initializable, ISemver {
    /// @notice The L1 gas limit set when eth is withdrawn using the receive() function.
    uint256 internal constant RECEIVE_DEFAULT_GAS_LIMIT = 100_000;

    /// @notice The current message version identifier.
    uint16 public constant MESSAGE_VERSION = 2;

    /// @dev The maximum height of the withdraw merkle tree.
    uint256 private constant MAX_TREE_HEIGHT = 40;

    /// @notice Includes the message hashes for all withdrawals
    mapping(bytes32 => bool) public sentMessages;        // Slot 00 = 0x00

    /// @notice A unique value hashed with each withdrawal.
    ///         It represents the index of the next message to be received
    ///         and the total number of messages sent.
    uint240 internal msgNonce;                           // Slot 01 = 0x01

    uint256[12] spacer_2_0_384;                          // Slot 02 - 13 = 0x02 - 0x0d

    /// @notice Contract that controls whether pausing is enabled
    AccessControlPausable public accessController;       // Slot 14 = 0x0e

    /// @notice The merkle root of the current merkle tree.
    /// @dev This is actual equal to `rightHashes[n]`.
    bytes32 public messageRoot;                          // Slot 15 = 0x0f

    /// @notice The list of minimum merkle proofs needed to compute next root.
    /// @dev Only first `h` elements are used, where `h` is the minimum value that `2^{h+1} >= msgNonce`.
    /// It means we only use `h = floor(log_2(msgNonce) + 1)` leaf nodes to construct the merkle tree.
    /// We edit the leftHashes array during the root update operation.
    /// The left hashes is the array of the elements which are left siblings
    /// of the nodes on the path from the last leaf to the root.
    bytes32[MAX_TREE_HEIGHT] public leftHashes;         // Slots 16 - 55 = 0x10 - 0x37

    /// @notice The list of zero hash in each height.
    bytes32[MAX_TREE_HEIGHT] private rightHashes;       // Slots 56 - 95 = 0x38 - 0x5f

    /// @notice Total number of withdrawals pre-fork
    uint256 internal totalV0Withdrawals;                // Slot 96 = 0x60

    /// @notice The number of withdrawals that have been sent since genesis.
    function totalWithdrawals() public view returns (uint256) {
        return uint256(msgNonce) + totalV0Withdrawals;
    }


    /// @notice Emitted any time a withdrawal is initiated.
    /// @param nonce          Unique value corresponding to each withdrawal.
    /// @param sender         The L2 account address which initiated the withdrawal.
    /// @param target         The L1 account address the call will be send to.
    /// @param value          The ETH value submitted for withdrawal, to be forwarded to the target.
    /// @param gasLimit       The minimum amount of gas that must be provided when withdrawing.
    /// @param data           The data to be forwarded to the target on L1.
    /// @param withdrawalHash The hash of the withdrawal.
    event MessagePassed(
        uint256 indexed nonce,
        address indexed sender,
        address indexed target,
        uint256 value,
        uint256 gasLimit,
        bytes data,
        bytes32 withdrawalHash
    );

    /// @custom:semver 2.2.0
    string public constant version = "2.2.0";

    /// @notice Constructs the SuperchainConfig contract.
    constructor() { _disableInitializers(); }

    /// @notice Initializer.
    function initialize() public reinitializer(2) {
        accessController = AccessControlPausable(Predeploys.L2_CONTROLLER);

        // Store the total number of withdrawals pre-fork
        totalV0Withdrawals = uint256(msgNonce);

        /// Append-only Merkle tree initialisation
        _initializeMerkleTree();
    }

    /// @notice This initializes the merkle tree
    /// In the beginning the tree contains 2^MAX_TREE_HEIGHT leaves, each equal to 0x00
    /// At each height the nodes are equal, and they are saved in the rightHashes array
    function _initializeMerkleTree() internal {
        // Reset the nonce post-fork
        msgNonce = 0;

        // Reset the message root post-fork (sanity check)
        messageRoot = bytes32(0);

        // Assign values to left hashes to decrease user-side costs when assigning for the first time
        for (uint256 height = 0; height < MAX_TREE_HEIGHT; height++) {
            leftHashes[height] = 0xFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFFF;
        }
        // Compute hashes in empty sparse Merkle tree
        for (uint256 height = 0; height + 1 < MAX_TREE_HEIGHT; height++) {
            rightHashes[height + 1] = _efficientHash(rightHashes[height], rightHashes[height]);
        }
    }

    /// @notice Allows users to withdraw ETH by sending directly to this contract.
    receive() external payable {
        initiateWithdrawal(msg.sender, RECEIVE_DEFAULT_GAS_LIMIT, bytes(""));
    }

    /// @notice This function should return true if the contract is paused.
    function paused() public view returns (bool) {
        return accessController.paused();
    }

    /// @notice Sends a message from L2 to L1.
    /// @param _target   Address to call on L1 execution.
    /// @param _gasLimit Minimum gas limit for executing the message on L1.
    /// @param _data     Data to forward to L1 target.
    function initiateWithdrawal(address _target, uint256 _gasLimit, bytes memory _data) public payable {
        if (paused()) {
            revert("L2ToL1MessagePasser: paused");
        }

        bytes32 withdrawalHash = Hashing.hashWithdrawal(
            Types.WithdrawalTransaction({
                nonce: messageNonce(),
                sender: msg.sender,
                target: _target,
                value: msg.value,
                gasLimit: _gasLimit,
                data: _data
            })
        );

        _appendMessageHash(withdrawalHash);

        emit MessagePassed(messageNonce(), msg.sender, _target, msg.value, _gasLimit, _data, withdrawalHash);

        unchecked {
            ++msgNonce;
        }
    }

    /// @notice Retrieves the next message nonce. Message version will be added to the upper two
    ///         bytes of the message nonce. Message version allows us to treat messages as having
    ///         different structures.
    /// @return Nonce of the next message to be sent, encoded together with the message version.
    function messageNonce() public view returns (uint256) {
        return Encoding.encodeVersionedNonce(msgNonce, MESSAGE_VERSION);
    }


    /// @notice The function appends a new message hash to the merkle tree.
    /// @param _messageHash The hash of the message to be appended.
    /// Hashes are appended as leaves in the tree, and the root is updated.
    /// The root of the tree is the lowest node on the leftmost path which
    /// is above all appended hashes.
    function _appendMessageHash(bytes32 _messageHash) internal {
        require(rightHashes[1] != bytes32(0), "call before initialization");

        uint240 _currentMessageIndex = msgNonce;
        bytes32 _hash = _messageHash;
        uint256 _height = 0;

        while (_currentMessageIndex != 0) {
            if (_currentMessageIndex % 2 == 0) {
                // it may be used in next round.
                leftHashes[_height] = _hash;
                // it's a left child, the right child must be null
                _hash = _efficientHash(_hash, rightHashes[_height]);
            } else {
                // it's a right child, use previously computed hash
                _hash = _efficientHash(leftHashes[_height], _hash);
            }
            unchecked {
                _height += 1;
            }
            _currentMessageIndex >>= 1;
        }

        leftHashes[_height] = _hash;
        messageRoot = _hash;
    }


    /// @notice Computes the hash of two values.
    /// @dev This is a more efficient version of keccak256(a, b) that uses inline assembly.
    /// @param a First value to hash.
    /// @param b Second value to hash.
    /// @return value The hash of the two values.
    function _efficientHash(bytes32 a, bytes32 b) private pure returns (bytes32 value) {
        // solhint-disable-next-line no-inline-assembly
        assembly {
            mstore(0x00, a)
            mstore(0x20, b)
            value := keccak256(0x00, 0x40)
        }
    }

    /// @notice Checks if a given nonce has already been used for a withdrawal.
    /// @param _nonce The versioned nonce to check (includes version in upper 16 bits).
    /// @return True if the nonce has been used, false otherwise.
    function isUsedNonceForWithdrawal(uint256 _nonce) public view returns (bool) {
        // Nonce has a version stored as a bit in the highest byte - this is masked out here.
        (uint240 _msgNonce, uint16 _msgVersion) = Encoding.decodeVersionedNonce(_nonce);
        return (
            _msgVersion == 1 && _msgNonce < totalV0Withdrawals
            ) || (
            _msgVersion == 2 && _msgNonce < msgNonce
            );
    }
}
