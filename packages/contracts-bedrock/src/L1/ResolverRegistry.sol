// SPDX-License-Identifier: MIT
pragma solidity 0.8.20;

import { Initializable } from "@openzeppelin/contracts-upgradeable/proxy/utils/Initializable.sol";
import { CrossDomainMessenger } from "src/universal/CrossDomainMessenger.sol";
import { RLPWriter } from "src/libraries/rlp/RLPWriter.sol";
import { L2OutputOracle } from "src/L1/L2OutputOracle.sol";
import { L1CrossDomainMessenger } from "src/L1/L1CrossDomainMessenger.sol";
import { OptimismPortal } from "src/L1/OptimismPortal.sol";
import { Types } from "src/libraries/Types.sol";
import { ISemver } from "src/universal/ISemver.sol";
import { CREATE3 } from "@rari-capital/solmate/src/utils/CREATE3.sol";
import { Bytes32AddressLib } from "@rari-capital/solmate/src/utils/Bytes32AddressLib.sol";

/// @title ResolverRegistry
/// @notice Contract to register Resolver contracts that will produce the storage slot corresponding to an user
/// ERC20token balance, ownership of an ERC721 token, or the ability to resolve the balance of ETH or ERC20 held by a
/// smart contract on L2 that a user is entilted to. Also includes default resolver implemetations for contracts
/// that did not register resolvers.
contract ResolverRegistry is Initializable, ISemver {
    using Bytes32AddressLib for bytes32;

    /// @notice Messenger contract on this domain.
    CrossDomainMessenger public messenger;

    ///@notice A list of Contract addresses on L2 to corresponding Resolver contract on L1.
    mapping(address => address) public resolvers;

    /// @notice Semantic version.
    /// @custom:semver 1.0.0
    string public constant version = "1.0.0";

    /// @notice Event emitted when a resolver is registered for a l2Contract.
    /// @param l2Contract Address of the l2Contract to which a resolver was registered.
    /// @param newResolver Address of the resolver that was reigstered.
    event ResolverAdded(address indexed l2Contract, address indexed newResolver);

    constructor() {
        initialize({ _messenger: CrossDomainMessenger(address(0)) });
    }

    /// @notice Initializer.
    /// @param _messenger        Contract for the CrossDomainMessenger on this network.
    function initialize(CrossDomainMessenger _messenger) public initializer {
        messenger = _messenger;
    }

    /// @notice Function to register resolver contracts.
    /// @dev This function can only be used by performing a cross chain call from L2 cross domain messenger.
    /// @param _resolver Adress of the resolver contract.
    function setResolver(address _resolver) external {
        require(msg.sender == address(messenger));
        address sender = messenger.xDomainMessageSender();
        resolvers[sender] = _resolver;
        emit ResolverAdded(sender, _resolver);
    }

    /// @notice Function for the l2contract deployer to register a resolver contract.
    /// @param _resolver Address of the resolver contract.
    /// @param _l2Contract Address of the l2Contract that the resolver is being registered for.
    /// @param _nonce Nonce of the the transaction that deployed the l2Contract.
    function setResolverByDeployer(address _resolver, address _l2Contract, uint64 _nonce) external {
        L2OutputOracle l2Oracle = _getL2OutputOracle();

        Types.OutputProposal memory lastSubmittedRoot = l2Oracle.getL2Output(l2Oracle.latestOutputIndex());
        uint256 timeLimitOutputRootSubmissionSeconds = l2Oracle.timeLimitOutputRootSubmissionSeconds() * 2;

        require(
            lastSubmittedRoot.timestamp + timeLimitOutputRootSubmissionSeconds < block.timestamp,
            "ResolverRegistry: Not enough time has passed to register resolver on L1"
        );

        bytes[] memory input = new bytes[](2);
        input[0] = RLPWriter.writeAddress(msg.sender);
        input[1] = RLPWriter.writeUint(_nonce);

        require(
            _l2Contract == keccak256(RLPWriter.writeList(input)).fromLast20Bytes(),
            "ResolverRegistry: Not contract deployer"
        );
        resolvers[_l2Contract] = _resolver;

        emit ResolverAdded(_l2Contract, _resolver);
    }

    /// @notice Function for the l2contract deployer to register a resolver contract that was deployed using create2.
    /// @param _resolver Address of the resolver contract.
    /// @param _l2Contract Address of the l2Contract that the resolver is being registered for.
    /// @param _factory Address of the factory contract that was used to deploy the _l2contract.
    /// @param _salt Salt that was used in conjuction with the msg.sender to set the salt of create2 opcode.
    /// @param _byteCodeHash Hash of the bytecode of _l2Contract.
    function setResolverByDeployer2(
        address _resolver,
        address _l2Contract,
        address _factory,
        bytes32 _salt,
        bytes32 _byteCodeHash
    )
        external
    {
        L2OutputOracle l2Oracle = _getL2OutputOracle();

        Types.OutputProposal memory lastSubmittedRoot = l2Oracle.getL2Output(l2Oracle.latestOutputIndex());
        uint256 timeLimitOutputRootSubmissionSeconds = l2Oracle.timeLimitOutputRootSubmissionSeconds() * 2;

        require(
            lastSubmittedRoot.timestamp + timeLimitOutputRootSubmissionSeconds < block.timestamp,
            "ResolverRegistry: Not enough time has passed to register resolver on L1"
        );

        address computedContractAddress = keccak256(
            abi.encodePacked(
                bytes1(0xff), _factory, keccak256(abi.encode(msg.sender, l2Oracle.l2ChainId(), _salt)), _byteCodeHash
            )
        ).fromLast20Bytes();

        require(_l2Contract == computedContractAddress, "ResolverRegistry: Not contract deployer");
        resolvers[_l2Contract] = _resolver;
        emit ResolverAdded(_l2Contract, _resolver);
    }

    /// @notice Function for the l2contract deployer to register a resolver contract that was deployed using create3.
    /// @param _resolver Address of the resolver contract.
    /// @param _l2Contract Address of the l2Contract that the resolver is being registered for.
    /// @param _factory Address of the factory contract that was used to deploy the _l2contract.
    /// @param _salt Salt that was used in conjuction with the msg.sender to set the salt of create2 opcode.
    function setResolverByDeployer3(address _resolver, address _l2Contract, address _factory, bytes32 _salt) external {
        L2OutputOracle l2Oracle = _getL2OutputOracle();

        Types.OutputProposal memory lastSubmittedRoot = l2Oracle.getL2Output(l2Oracle.latestOutputIndex());
        uint256 timeLimitOutputRootSubmissionSeconds = l2Oracle.timeLimitOutputRootSubmissionSeconds() * 2;

        require(
            lastSubmittedRoot.timestamp + timeLimitOutputRootSubmissionSeconds < block.timestamp,
            "ResolverRegistry: Not enough time has passed to register resolver on L1"
        );

        address proxy = keccak256(
            abi.encodePacked(
                bytes1(0xFF),
                _factory,
                keccak256(abi.encode(msg.sender, l2Oracle.l2ChainId(), _salt)),
                CREATE3.PROXY_BYTECODE_HASH
            )
        ).fromLast20Bytes();

        address computedContractAddress = keccak256(abi.encodePacked(hex"d694", proxy, hex"01")).fromLast20Bytes();

        require(_l2Contract == computedContractAddress, "ResolverRegistry: Not contract deployer");
        resolvers[_l2Contract] = _resolver;
        emit ResolverAdded(_l2Contract, _resolver);
    }

    function _getL2OutputOracle() internal view returns (L2OutputOracle) {
        return OptimismPortal(L1CrossDomainMessenger(address(messenger)).portal()).l2Oracle();
    }
}
