// SPDX-License-Identifier: MIT
pragma solidity ^0.8.0;

import { SecureMerkleTrie } from "src/libraries/trie/SecureMerkleTrie.sol";
import { RLPWriter } from "src/libraries/rlp/RLPWriter.sol";
import { Types } from "src/libraries/Types.sol";

/// @title StateVerifier
/// @notice Verifies merkle proofs for account state, storage proof for ERC20 balance and storage proof of ERC721 token
/// ownership.
library StateVerifier {
    /// @notice Verfies merkle proof for account state.
    /// @param _account Address of the account to verify.
    /// @param _accountState State of the account, nonce, balance, storageRoot, and codeHash.
    /// @param _proof Merkle trie inclusion proof for the desired account.
    /// @param _stateRoot Root of the merkle trie of the blockchain state.
    function verifyAccountState(
        address _account,
        Types.AccountState memory _accountState,
        bytes[] memory _proof,
        bytes32 _stateRoot
    )
        public
        pure
        returns (bool)
    {
        //Account value on the state trie is composed of the following components RLP encoded
        bytes[] memory input = new bytes[](4);
        input[0] = RLPWriter.writeUint(_accountState.nonce);
        input[1] = RLPWriter.writeUint(_accountState.balance);
        input[2] = RLPWriter.writeBytes(abi.encode(_accountState.storageRoot));
        input[3] = RLPWriter.writeBytes(abi.encode(_accountState.codeHash));
        bytes memory value = RLPWriter.writeList(input);

        //Verify the Account balance, nonce, storageRoot, codeHash are correct given the stateRoot
        return SecureMerkleTrie.verifyInclusionProof(abi.encodePacked(_account), value, _proof, _stateRoot);
    }

    /// @notice Verifies merkle proof of storage slot
    /// @param _storageKey Storage slot corresponding to the user ERC20 balance.
    /// @param _tokenBalance User token balance.
    /// @param _storageProof Merkle trie inclusion proof for the desired user balance.
    /// @param _storageRoot Root of the merkle trie of the account storage.
    function verifyERC20Balance(
        bytes32 _storageKey,
        uint256 _tokenBalance,
        bytes[] memory _storageProof,
        bytes32 _storageRoot
    )
        public
        pure
        returns (bool)
    {
        //Verify the balance for the user address is correct
        return SecureMerkleTrie.verifyInclusionProof(
            abi.encodePacked(_storageKey), RLPWriter.writeUint(_tokenBalance), _storageProof, _storageRoot
        );
    }

    /// @notice Verifies merkle proof of storage slot
    /// @param _storageKey Storage slot corresponding to the owner of ERC721 token.
    /// @param _owner Address of the token owner.
    /// @param _storageProof Merkle trie inclusion proof for the desired token owner.
    /// @param _storageRoot  Root of the merkle trie of the account storage.
    function verifyERC721Owner(
        bytes32 _storageKey,
        address _owner,
        bytes[] memory _storageProof,
        bytes32 _storageRoot
    )
        public
        pure
        returns (bool)
    {
        //Verify the owner of the corresponding tokenId is correct
        return SecureMerkleTrie.verifyInclusionProof(
            abi.encodePacked(_storageKey), RLPWriter.writeAddress(_owner), _storageProof, _storageRoot
        );
    }
}
