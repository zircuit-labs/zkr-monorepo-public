// SPDX-License-Identifier: UNLICENSED
pragma solidity ^0.8.13;

import "@openzeppelin/contracts/access/Ownable.sol";

/// @title MerkleRoot
/// @notice Stores a merkle root over sls data, allows the owner to update it
contract MerkleRoot is Ownable {
    bytes32 private merkleRoot;
    uint256 private updatedAt;

    // Event emitted every time the Merkle root is updated
    event MerkleRootUpdated(bytes32 indexed newMerkleRoot, uint256 timestamp);

    /// @notice Initializes the contract with a non-zero initial Merkle root
    /// @param initialMerkleRoot The initial Merkle root to set
    constructor(bytes32 initialMerkleRoot) Ownable(msg.sender) {
        require(initialMerkleRoot != bytes32(0), "initial merkle root must be non-zero value");
        require(msg.sender != address(0), "initial owner must be non-zero value");

        merkleRoot = initialMerkleRoot;
        updatedAt = block.timestamp;

        emit MerkleRootUpdated(initialMerkleRoot, updatedAt);
    }

    /// @notice Returns the current Merkle root
    function getMerkleRoot() external view returns (bytes32) {
        return merkleRoot;
    }

    /// @notice Returns the time of the latest update
    function getUpdatedAt() external view returns (uint256) {
        return updatedAt;
    }

    /// @notice Returns the contract state (merkle root and updatedAt)
    function getState() external view returns (bytes32, uint256) {
        return (merkleRoot, updatedAt);
    }

    /// @notice Updates the Merkle root (owner-only)
    /// @param newMerkleRoot The new Merkle root to set
    function updateMerkleRoot(bytes32 newMerkleRoot) external onlyOwner {
        require(newMerkleRoot != bytes32(0), "new merkle root must be non-zero value");
        require(newMerkleRoot != merkleRoot, "merkle root is unchanged");

        merkleRoot = newMerkleRoot;
        updatedAt = block.timestamp;

        emit MerkleRootUpdated(newMerkleRoot, updatedAt);
    }
}
