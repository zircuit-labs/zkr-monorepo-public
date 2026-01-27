// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import { Initializable } from "@openzeppelin/contracts-upgradeable/proxy/utils/Initializable.sol";
import { OwnableUpgradeable } from "@openzeppelin/contracts-upgradeable/access/OwnableUpgradeable.sol";

/// @custom:proxied true
/// @custom:predeploy 0x4200000000000000000000000000000000000075
/// @title SLSStray
/// @notice Stores a merkle root value over SLS data; only owner can update it (upgradeable + initializer)
contract SLSStray is Initializable, OwnableUpgradeable {
    bytes32 private merkleRoot;
    uint256 private updatedAt;

    event MerkleRootUpdated(bytes32 indexed newMerkleRoot, uint256 timestamp);

    // Prevent someone from initializing the implementation directly.
    constructor() {
        _disableInitializers();
    }

    // Initializer (runs once via the PROXY)
    /// @notice Initializes owner + initial root (must be called through the proxy during genesis)
    /// @param initialMerkleRoot Non-zero initial Merkle root
    /// @param _owner Owner address (non-zero)
    function initialize(bytes32 initialMerkleRoot, address _owner) public initializer {
        require(initialMerkleRoot != bytes32(0), "SLSStray: zero merkle root");
        require(_owner != address(0), "SLSStray: zero owner");

         __Ownable_init(_owner);
        
        merkleRoot = initialMerkleRoot;
        updatedAt = block.timestamp;

        emit MerkleRootUpdated(initialMerkleRoot, updatedAt);
    }

    function getMerkleRoot() external view returns (bytes32) {
        return merkleRoot;
    }

    function getUpdatedAt() external view returns (uint256) {
        return updatedAt;
    }

    function getState() external view returns (bytes32, uint256) {
        return (merkleRoot, updatedAt);
    }

    function updateMerkleRoot(bytes32 newMerkleRoot) external onlyOwner {
        require(newMerkleRoot != bytes32(0), "SLSStray: zero merkle root");
        require(newMerkleRoot != merkleRoot, "SLSStray: unchanged");

        merkleRoot = newMerkleRoot;
        updatedAt = block.timestamp;

        emit MerkleRootUpdated(newMerkleRoot, updatedAt);
    }
}
