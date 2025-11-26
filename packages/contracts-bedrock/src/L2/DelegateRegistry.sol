// SPDX-License-Identifier: MIT
pragma solidity 0.8.20;

/// @title  DelegateRegistry
/// @notice Contract to register a delegate that can escape ETH and ERC20 tokens on behalf of the account.
contract DelegateRegistry {
    mapping(address => address) public delegates;

    /// @notice Function to register a delegate that can escape on behalf of the account.
    /// @param _delegate Address of the delegate that can escape tokens.
    function setDelegate(address _delegate) external {
        delegates[msg.sender] = _delegate;
    }
}
