// SPDX-License-Identifier: MIT
pragma solidity 0.8.20;

import { Types } from "src/libraries/Types.sol";

/// @title IEscapeResolver
/// @notice Functions that Escape Resolvers must implement to allow users to remove their funds from L2 contract.
interface IEscapeResolver {
    /// @notice Function to determine how much ETH a given user is entitled to remove.
    /// @param _user Address of the user
    /// @param _state State of corresponding L2 contract that owns the ETH.
    /// @param _data Extra data needed to determine how much ETH the user can remove.
    function userEscapableETHBalance(
        address _user,
        Types.AccountState memory _state,
        bytes memory _data
    )
        external
        returns (uint256);

    /// @notice Function to determine how much ERC20 a given user is entitled to remove.
    /// @param _user Address of the user.
    /// @param _token L2 Token address that the user wants to escape.
    /// @param _stateRoot Last valid state root of the L2 Blockchain.
    /// @param _data Extra data needed to determine how much ERC20 the user can remove.
    function userEscapableERC20Balance(
        address _user,
        address _token,
        bytes32 _stateRoot,
        bytes memory _data
    )
        external
        returns (uint256);
}
