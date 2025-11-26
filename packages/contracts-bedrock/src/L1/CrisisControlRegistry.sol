// SPDX-License-Identifier: MIT
pragma solidity 0.8.20;

import {ISemver} from 'src/universal/ISemver.sol';
import {Ownable2StepUpgradeable} from '@openzeppelin/contracts-upgradeable/access/Ownable2StepUpgradeable.sol';
import {L2OutputOracle} from 'src/L1/L2OutputOracle.sol';

/// @custom:proxied
/// @title CrisisControlRegistry
/// @notice The CrisisControlRegistry contract is for instructing the crisis control feature of the derivation flow
contract CrisisControlRegistry is Ownable2StepUpgradeable, ISemver {
  /// @notice Each entry contains the interval + hashes of the interval and the L1 block number
  /// when the entry was recorded. This enables querying the txHashes of the entry by fetching the
  /// receipts of `blockNumber`
  struct CrisisControlEntry {
    // block number of the L1 block that contains the receipt to look up the tx hashes
    uint64 blockNumber;
    // block number start of rederivation
    uint64 l2StartNum;
    // block number until which to perform the rederivation
    uint64 l2EndNum;
    // block hash before the rederivation
    bytes32 l2StartHash;
    // block hash before the rederivation
    bytes32 l2EndHash;
    // l1 block numbers that contain the tx hash receipts
    uint64[] txHashL1BlockNumbers;
  }

  /// @notice entries may accidentally be recorded with invalid parameters and rejected by the derivation protocol,
  /// which is why they explicitly need to be finalized/deleted before the next one can be recorded.
  /// This ensures it is possible to resubmit correct data after a failed attempt as overlapping entries are not allowed
  bool public pendingFinalization;

  /// @notice number of the last block where an entry was recorded to limit recording to once per block
  uint256 private lastRecordedBlockNum;

  /// @notice records the basic data of entries that have already been submitted
  CrisisControlEntry[] internal entries;

  /// @notice address of the L2OutputOracle contract
  L2OutputOracle public l2OutputOracle;

  /// @notice L1 block numbers that contain the receipts with transaction hash events
  uint64[] public buildEntryBlocks;

  /// @notice number of the last block where building an entry was aborted
  uint256 private lastAbortedBlockNum;

  /// @notice Semantic version.
  /// @custom:semver 0.1.0
  string public constant version = '0.1.0';

  /// @notice the event that is emitted when a new entry is recorded
  event NewCrisisControl(
    uint256 indexed index,
    CrisisControlEntry entry
  );

  /// @notice the event that is emitted when an entry is being built
  event TxHashes(
    uint256 indexed index,
    bytes32[] txHashes
  );

  /// @notice the event that is emitted when an entry is being aborted
  event AbortedBuildingEntry(uint256 indexed count);

  /// @notice the event that is emitted when a new entry is removed
  event RemovedCrisisControl(uint256 indexed index);

  /// @notice the event that is emitted when a new entry is confirmed
  event ConfirmedCrisisControl(uint256 indexed index);

  constructor() {
    initialize(address(0xdead), address(0xdead));
  }

  function initialize(
    address _owner,
    address _l2OutputOracle
  ) public initializer {
    __Ownable_init(_owner);
    l2OutputOracle = L2OutputOracle(_l2OutputOracle);
  }

  // ====== getters
  function getEntry(
    uint256 index
  ) external view returns (CrisisControlEntry memory entry) {
    if (entries.length <= index) {
      revert('CrisisControlRegistry: index out of range');
    }
    entry = entries[index];
  }

  function numEntries() external view returns (uint256) {
    return entries.length;
  }

  function latestEntry()
    external
    view
    returns (CrisisControlEntry memory entry)
  {
    uint256 len = entries.length;
    require(len > 0, 'CrisisControlRegistry: empty');
    entry = entries[len - 1];
  }

  // ====== state changing function

  /// @notice record an entry in the specified interval. Needs to be finalized after observing the result
  function recordEntry(
    uint64 l2StartNum,
    uint64 l2EndNum,
    bytes32 l2StartHash,
    bytes32 l2EndHash,
    uint256 numberOfEntries // expected buildEntryLength() to ensure none got reorged
  ) external onlyOwner {
    uint256 newEntryIdx = entries.length;
    uint64 lastEntryEnd = newEntryIdx == 0
      ? 0
      : entries[newEntryIdx - 1].l2EndNum;

    // enforce just one entry per block to make the derivation code simpler
    require(
      lastRecordedBlockNum != block.number,
      'CrisisControlRegistry: only one entry per block'
    );
    lastRecordedBlockNum = block.number;

    require(
      pendingFinalization == false,
      'CrisisControlRegistry: finalize last entry first'
    );
    require(
      l2StartNum > 0,
      'CrisisControlRegistry: start block cannot be genesis'
    );
    require(
      l2StartNum > lastEntryEnd,
      'CrisisControlRegistry: last entry overlaps with this one'
    );
    require(
      l2StartNum < l2EndNum,
      'CrisisControlRegistry: start block must be < end block'
    );
    require(
      buildEntryBlocks.length > 0,
      'CrisisControlRegistry: no tx hashes recorded'
    );
    require(
      buildEntryBlocks.length == numberOfEntries,
      'CrisisControlRegistry: build entry length mismatch'
    );

    try l2OutputOracle.getL2OutputIndexAfter(l2StartNum) returns (
      uint256 outputIdx
    ) {
      require(
        !l2OutputOracle.isL2OutputFinalized(outputIdx),
        'CrisisControlRegistry: start is already finalized'
      );
    } catch (bytes memory reason) {
      if (reason.length == 0) revert();
      // make sure the reason for the revert is that the block has not been proposed yet.
      // if that's not the case, we ran into some other unexpected issue and cannot assume it's safe to continue
      if (bytes4(reason) != L2OutputOracle.BlockNotProposed.selector) {
        assembly {
          // We use Yul's revert() to bubble up errors from the target contract.
          revert(add(32, reason), mload(reason))
        }
      }
    }

    CrisisControlEntry memory entry = CrisisControlEntry({
      blockNumber: uint64(block.number),
      l2EndNum: l2EndNum,
      l2StartNum: l2StartNum,
      l2StartHash: l2StartHash,
      l2EndHash: l2EndHash,
      txHashL1BlockNumbers: buildEntryBlocks
    });
    entries.push(entry);
    emit NewCrisisControl(newEntryIdx, entry);
    pendingFinalization = true;
    _resetNewEntryL1Blocks();
  }

  /// @notice return the number of blocks that have been recorded so far
  function buildEntryLength() external view returns (uint256){
    return buildEntryBlocks.length;
  }

  /// @notice add a new set of transaction hashes to the current entry
  function buildEntryAdd(bytes32[] memory txHashes) external onlyOwner {
    // we don't allow adding new entries in the same block that building was aborted
    // to ensure there is no ambiguity between TxHashes events within a block
    require(
      lastAbortedBlockNum != block.number,
      'CrisisControlRegistry: cannot build in the same block as aborted'
    );
    require(
      txHashes.length > 0,
      'CrisisControlRegistry: txHashes cannot be empty'
    );
    uint256 idx = buildEntryBlocks.length;
    buildEntryBlocks.push(uint64(block.number));
    emit TxHashes(idx, txHashes);
  }

  /// @notice abort building the current entry
  function buildEntryAbort() external onlyOwner {
    require(
      buildEntryBlocks.length > 0,
      'CrisisControlRegistry: no entry being built'
    );
    uint256 len = buildEntryBlocks.length;
    _resetNewEntryL1Blocks();
    emit AbortedBuildingEntry(len);
    lastAbortedBlockNum = block.number;
  }

  function _resetNewEntryL1Blocks() internal {
    // setting the slot to zero will essentially reset it
    assembly {
      sstore(buildEntryBlocks.slot, 0)
    }
  }

  /// @notice Finalize a successful entry
  function confirmEntry(uint256 idxToFinalize) external onlyOwner {
    require(
      pendingFinalization,
      'CrisisControlRegistry: no pending finalization'
    );
    uint256 lastIdx = entries.length - 1;
    require(
      lastIdx == idxToFinalize,
      'CrisisControlRegistry: trying to confirm non-latest entry'
    );

    pendingFinalization = false;
    emit ConfirmedCrisisControl(idxToFinalize);
  }

  /// @notice Delete an unsuccessful entry
  function removeEntry(uint256 idxToRemove) external onlyOwner {
    require(
      pendingFinalization,
      'CrisisControlRegistry: no pending finalization'
    );
    uint256 lastIdx = entries.length - 1;
    require(
      lastIdx == idxToRemove,
      'CrisisControlRegistry: trying to remove non-latest entry'
    );

    // remove the last entry since it must have failed to allow retrying the same interval
    entries.pop();
    pendingFinalization = false;
    emit RemovedCrisisControl(idxToRemove);
  }
}
