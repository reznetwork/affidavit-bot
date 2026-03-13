// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

/**
 * @title Anchor
 * @dev Immutable Chat Registry - Merkle root anchoring contract.
 * Maps TenantID -> ChatID -> MerkleRoot -> Timestamp for proof of existence.
 */
contract Anchor {
    struct AnchorRecord {
        bytes32 merkleRoot;
        uint256 timestamp;
    }

    // tenantId => chatId => list of anchors (ordered by timestamp)
    mapping(string => mapping(string => AnchorRecord[])) private _anchors;

    event Anchored(
        string indexed tenantId,
        string indexed chatId,
        bytes32 merkleRoot,
        uint256 timestamp
    );

    /**
     * @dev Anchor a Merkle root for a tenant's chat.
     */
    function anchor(
        string calldata tenantId,
        string calldata chatId,
        bytes32 merkleRoot
    ) external {
        _anchors[tenantId][chatId].push(
            AnchorRecord({merkleRoot: merkleRoot, timestamp: block.timestamp})
        );
        emit Anchored(tenantId, chatId, merkleRoot, block.timestamp);
    }

    /**
     * @dev Get the latest anchor for a tenant's chat.
     */
    function getLatest(
        string calldata tenantId,
        string calldata chatId
    ) external view returns (bytes32 merkleRoot, uint256 timestamp) {
        AnchorRecord[] storage records = _anchors[tenantId][chatId];
        require(records.length > 0, "Anchor: no anchor found");
        AnchorRecord storage latest = records[records.length - 1];
        return (latest.merkleRoot, latest.timestamp);
    }

    /**
     * @dev Get anchor count for a tenant's chat.
     */
    function getAnchorCount(
        string calldata tenantId,
        string calldata chatId
    ) external view returns (uint256) {
        return _anchors[tenantId][chatId].length;
    }

    /**
     * @dev Get anchor at index for verification.
     */
    function getAnchorAt(
        string calldata tenantId,
        string calldata chatId,
        uint256 index
    ) external view returns (bytes32 merkleRoot, uint256 timestamp) {
        AnchorRecord[] storage records = _anchors[tenantId][chatId];
        require(index < records.length, "Anchor: index out of bounds");
        AnchorRecord storage r = records[index];
        return (r.merkleRoot, r.timestamp);
    }
}
