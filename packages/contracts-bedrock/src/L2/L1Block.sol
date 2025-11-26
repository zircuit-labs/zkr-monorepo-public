// SPDX-License-Identifier: MIT
pragma solidity 0.8.20;

import { ISemver } from "src/universal/ISemver.sol";

/// @custom:proxied
/// @custom:predeploy 0x4200000000000000000000000000000000000015
/// @title L1Block
/// @notice The L1Block predeploy gives users access to information about the last known L1 block.
///         Values within this contract are updated once per epoch (every L1 block) and can only be
///         set by the "depositor" account, a special system address. Depositor account transactions
///         are created by the protocol whenever we move to a new epoch.
contract L1Block is ISemver {
    /// @notice Address of the special depositor account.
    address public constant DEPOSITOR_ACCOUNT = 0xDeaDDEaDDeAdDeAdDEAdDEaddeAddEAdDEAd0001;

    /// @notice The latest L1 block number known by the L2 system.
    uint64 public number;

    /// @notice The latest L1 timestamp known by the L2 system.
    uint64 public timestamp;

    /// @notice The latest L1 base fee.
    uint256 public basefee;

    /// @notice The latest L1 blockhash.
    bytes32 public hash;

    /// @notice The number of L2 blocks in the same epoch.
    uint64 public sequenceNumber;

    /// @notice The scalar value applied to the L1 blob base fee portion of the blob-capable L1 cost func.
    uint32 public blobBaseFeeScalar;

    /// @notice The scalar value applied to the L1 base fee portion of the blob-capable L1 cost func.
    uint32 public baseFeeScalar;

    /// @notice The versioned hash to authenticate the batcher by.
    bytes32 public batcherHash;

    /// @notice The overhead value applied to the L1 portion of the transaction fee.
    /// @custom:legacy
    uint256 public l1FeeOverhead;

    /// @notice The scalar value applied to the L1 portion of the transaction fee.
    /// @custom:legacy
    uint256 public l1FeeScalar;

    /// @notice The latest L1 blob base fee.
    uint256 public blobBaseFee;

    /// @notice The constant value applied to the operator fee.
    uint64 public operatorFeeConstant;

    /// @notice The scalar value applied to the operator fee.
    uint32 public operatorFeeScalar;

    /// @notice Reserve extra slots (to a total of 50) in the storage layout for future upgrades.
    uint256[41] private __gap;

    /// @notice The bitmap specifying the deposits that have been excluded
    bytes public depositExclusions;

    /// @custom:semver 1.3.0
    string public constant version = "1.3.0";

    /// @custom:legacy
    /// @notice Updates the L1 block values.
    /// @param _number         L1 blocknumber.
    /// @param _timestamp      L1 timestamp.
    /// @param _basefee        L1 basefee.
    /// @param _hash           L1 blockhash.
    /// @param _sequenceNumber Number of L2 blocks since epoch start.
    /// @param _batcherHash    Versioned hash to authenticate batcher by.
    /// @param _l1FeeOverhead  L1 fee overhead.
    /// @param _l1FeeScalar    L1 fee scalar.
    function setL1BlockValues(
        uint64 _number,
        uint64 _timestamp,
        uint256 _basefee,
        bytes32 _hash,
        uint64 _sequenceNumber,
        bytes32 _batcherHash,
        uint256 _l1FeeOverhead,
        uint256 _l1FeeScalar
    )
        external
    {
        _setL1BlockValues(_number, _timestamp, _basefee, _hash, _sequenceNumber, _batcherHash, _l1FeeOverhead, _l1FeeScalar, "");
    }

    /// @notice Updates the L1 block values.
    /// @param _number         L1 blocknumber.
    /// @param _timestamp      L1 timestamp.
    /// @param _basefee        L1 basefee.
    /// @param _hash           L1 blockhash.
    /// @param _sequenceNumber Number of L2 blocks since epoch start.
    /// @param _batcherHash    Versioned hash to authenticate batcher by.
    /// @param _l1FeeOverhead  L1 fee overhead.
    /// @param _l1FeeScalar    L1 fee scalar.
    /// @param _depositExclusions Bitmap excluding deposit transactions
    function setL1BlockValues(
        uint64 _number,
        uint64 _timestamp,
        uint256 _basefee,
        bytes32 _hash,
        uint64 _sequenceNumber,
        bytes32 _batcherHash,
        uint256 _l1FeeOverhead,
        uint256 _l1FeeScalar,
        bytes memory _depositExclusions
    )
        external
    {
        _setL1BlockValues(_number, _timestamp, _basefee, _hash, _sequenceNumber, _batcherHash, _l1FeeOverhead, _l1FeeScalar, _depositExclusions);
    }

    function _setL1BlockValues(
        uint64 _number,
        uint64 _timestamp,
        uint256 _basefee,
        bytes32 _hash,
        uint64 _sequenceNumber,
        bytes32 _batcherHash,
        uint256 _l1FeeOverhead,
        uint256 _l1FeeScalar,
        bytes memory _depositExclusions
    ) internal {
        require(msg.sender == DEPOSITOR_ACCOUNT, "L1Block: only the depositor account can set L1 block values");

        number = _number;
        timestamp = _timestamp;
        basefee = _basefee;
        hash = _hash;
        sequenceNumber = _sequenceNumber;
        batcherHash = _batcherHash;
        l1FeeOverhead = _l1FeeOverhead;
        l1FeeScalar = _l1FeeScalar;
        depositExclusions = _depositExclusions;
    }

    /// @notice Updates the L1 block values for an Ecotone upgraded chain.
    /// Params are packed and passed in as raw msg.data instead of ABI to reduce calldata size.
    /// Params are expected to be in the following order:
    ///   1. _baseFeeScalar      L1 base fee scalar
    ///   2. _blobBaseFeeScalar  L1 blob base fee scalar
    ///   3. _sequenceNumber     Number of L2 blocks since epoch start.
    ///   4. _timestamp          L1 timestamp.
    ///   5. _number             L1 blocknumber.
    ///   6. _basefee            L1 base fee.
    ///   7. _blobBaseFee        L1 blob base fee.
    ///   8. _hash               L1 blockhash.
    ///   9. _batcherHash        Versioned hash to authenticate batcher by.
    function setL1BlockValuesEcotone() external {
        _setL1BlockValuesEcotone();
        assembly {
            // reset the deposit exclusions
            sstore(depositExclusions.slot, 0) // uint256
        }
    }

    /// @notice Updates the L1 block values for an Ecotone upgraded chain.
    /// Params are packed and passed in as raw msg.data instead of ABI to reduce calldata size.
    /// Params are expected to be in the following order:
    ///   1. _baseFeeScalar      L1 base fee scalar
    ///   2. _blobBaseFeeScalar  L1 blob base fee scalar
    ///   3. _sequenceNumber     Number of L2 blocks since epoch start.
    ///   4. _timestamp          L1 timestamp.
    ///   5. _number             L1 blocknumber.
    ///   6. _basefee            L1 base fee.
    ///   7. _blobBaseFee        L1 blob base fee.
    ///   8. _hash               L1 blockhash.
    ///   9. _batcherHash        Versioned hash to authenticate batcher by.
    ///   10. _depositExclusions Bitmap for which deposits are excluded
    function setL1BlockValuesEcotoneExclusions() external {
        _setL1BlockValuesEcotone();
        assembly {
            // load the length and store it at the slot of the array
            let exclusionLen := calldataload(164) // uint64, padded to uint256

            // compute the storage slot of the data
            mstore (0x00, depositExclusions.slot)
            let arrayStart := keccak256(0, 32)

            // check if short or long format
            // https://docs.soliditylang.org/en/v0.8.7/internals/layout_in_storage.html#bytes-and-string
            switch lt(exclusionLen, 32)
            case true {
                // short format stores the data directly in the storage slot for the array
                // length should be set to 2 * length to ensure the lowest bit is 0
                let data := calldataload(196)
                sstore(depositExclusions.slot, or(data, shl(1, exclusionLen)))
            }
            case false {
                // long format stores the just the length in the storage slot as
                // length * 2 + 1 to ensure the lowest bit is 1
                sstore(depositExclusions.slot, add(shl(1, exclusionLen), 1))
                // iterate over remaining bytes and copy them to storage
                for { let i := 0 } lt(i, exclusionLen) { i := add(i, 32) } {
                    sstore(add(arrayStart, div(i, 32)), calldataload(add(196, i)))
                }
            }
        }
    }

    /// @notice Updates the L1 block values for an Ecotone upgraded chain.
    /// Params are packed and passed in as raw msg.data instead of ABI to reduce calldata size.
    /// Params are expected to be in the following order:
    ///   1. _baseFeeScalar      L1 base fee scalar
    ///   2. _blobBaseFeeScalar  L1 blob base fee scalar
    ///   3. _sequenceNumber     Number of L2 blocks since epoch start.
    ///   4. _timestamp          L1 timestamp.
    ///   5. _number             L1 blocknumber.
    ///   6. _basefee            L1 base fee.
    ///   7. _blobBaseFee        L1 blob base fee.
    ///   8. _hash               L1 blockhash.
    ///   9. _batcherHash        Versioned hash to authenticate batcher by.
    function _setL1BlockValuesEcotone() internal {
        assembly {
            // Revert if the caller is not the depositor account.
            if xor(caller(), DEPOSITOR_ACCOUNT) {
                mstore(0x00, 0x3cc50b45) // 0x3cc50b45 is the 4-byte selector of "NotDepositor()"
                revert(0x1C, 0x04) // returns the stored 4-byte selector from above
            }
            // sequencenum (uint64), blobBaseFeeScalar (uint32), baseFeeScalar (uint32)
            sstore(sequenceNumber.slot, shr(128, calldataload(4)))
            // number (uint64) and timestamp (uint64)
            sstore(number.slot, shr(128, calldataload(20)))
            sstore(basefee.slot, calldataload(36)) // uint256
            sstore(blobBaseFee.slot, calldataload(68)) // uint256
            sstore(hash.slot, calldataload(100)) // bytes32
            sstore(batcherHash.slot, calldataload(132)) // bytes32
        }
    }

    /// @notice Updates the L1 block values for an Isthmus upgraded chain.
    /// Params are packed and passed in as raw msg.data instead of ABI to reduce calldata size.
    /// Params are expected to be in the following order:
    ///   1. _baseFeeScalar        L1 base fee scalar
    ///   2. _blobBaseFeeScalar    L1 blob base fee scalar
    ///   3. _sequenceNumber       Number of L2 blocks since epoch start.
    ///   4. _timestamp            L1 timestamp.
    ///   5. _number               L1 blocknumber.
    ///   6. _basefee              L1 base fee.
    ///   7. _blobBaseFee          L1 blob base fee.
    ///   8. _hash                 L1 blockhash.
    ///   9. _batcherHash          Versioned hash to authenticate batcher by.
    ///   10. _operatorFeeScalar   Operator fee scalar.
    ///   11. _operatorFeeConstant Operator fee constant.
    function setL1BlockValuesIsthmus() public {
        _setL1BlockValuesIsthmus();
        assembly {
            // reset the deposit exclusions
            sstore(depositExclusions.slot, 0) // uint256
        }
    }

    /// @notice Updates the L1 block values for an Isthmus upgraded chain.
    /// Params are packed and passed in as raw msg.data instead of ABI to reduce calldata size.
    /// Params are expected to be in the following order:
    ///   1. _baseFeeScalar        L1 base fee scalar
    ///   2. _blobBaseFeeScalar    L1 blob base fee scalar
    ///   3. _sequenceNumber       Number of L2 blocks since epoch start.
    ///   4. _timestamp            L1 timestamp.
    ///   5. _number               L1 blocknumber.
    ///   6. _basefee              L1 base fee.
    ///   7. _blobBaseFee          L1 blob base fee.
    ///   8. _hash                 L1 blockhash.
    ///   9. _batcherHash          Versioned hash to authenticate batcher by.
    ///   10. _operatorFeeScalar   Operator fee scalar.
    ///   11. _operatorFeeConstant Operator fee constant.
    ///   12. _depositExclusions   Bitmap for which deposits are excluded
    function setL1BlockValuesIsthmusExclusions() public {
        _setL1BlockValuesIsthmus();
        assembly {
            // load the length and store it at the slot of the array
            let exclusionLen := calldataload(176) // uint64, padded to uint256

            // compute the storage slot of the data
            mstore (0x00, depositExclusions.slot)
            let arrayStart := keccak256(0, 32)

            // check if short or long format
            // https://docs.soliditylang.org/en/v0.8.7/internals/layout_in_storage.html#bytes-and-string
            switch lt(exclusionLen, 32)
            case true {
                // short format stores the data directly in the storage slot for the array
                // length should be set to 2 * length to ensure the lowest bit is 0
                let data := calldataload(208)
                sstore(depositExclusions.slot, or(data, shl(1, exclusionLen)))
            }
            case false {
                // long format stores the just the length in the storage slot as
                // length * 2 + 1 to ensure the lowest bit is 1
                sstore(depositExclusions.slot, add(shl(1, exclusionLen), 1))
                // iterate over remaining bytes and copy them to storage
                for { let i := 0 } lt(i, exclusionLen) { i := add(i, 32) } {
                    sstore(add(arrayStart, div(i, 32)), calldataload(add(208, i)))
                }
            }
        }
    }

    /// @notice Updates the L1 block values for an Isthmus upgraded chain.
    /// Params are packed and passed in as raw msg.data instead of ABI to reduce calldata size.
    /// Params are expected to be in the following order:
    ///   1. _baseFeeScalar        L1 base fee scalar
    ///   2. _blobBaseFeeScalar    L1 blob base fee scalar
    ///   3. _sequenceNumber       Number of L2 blocks since epoch start.
    ///   4. _timestamp            L1 timestamp.
    ///   5. _number               L1 blocknumber.
    ///   6. _basefee              L1 base fee.
    ///   7. _blobBaseFee          L1 blob base fee.
    ///   8. _hash                 L1 blockhash.
    ///   9. _batcherHash          Versioned hash to authenticate batcher by.
    ///   10. _operatorFeeScalar   Operator fee scalar.
    ///   11. _operatorFeeConstant Operator fee constant.
    function _setL1BlockValuesIsthmus() internal {
        _setL1BlockValuesEcotone();
        assembly {
            // operatorFeeScalar (uint32), operatorFeeConstant (uint64)
            sstore(operatorFeeConstant.slot, shr(160, calldataload(164)))
        }
    }
}
