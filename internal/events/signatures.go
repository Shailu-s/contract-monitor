package events

import (
	"math/big"

	"github.com/ethereum/go-ethereum/common"
	"github.com/ethereum/go-ethereum/crypto"
)

// Well-known contract-change event signatures (topic0).
// ERC1967 / TransparentUpgradeableProxy, OpenZeppelin AccessControl.
var (
	// Upgraded(address) — ERC1967, TransparentUpgradeableProxy
	TopicUpgraded = topicSig("Upgraded(address)")
	// AdminChanged(address,address) — TransparentUpgradeableProxy
	TopicAdminChanged = topicSig("AdminChanged(address,address)")
	// BeaconUpgraded(address) — Beacon proxy
	TopicBeaconUpgraded = topicSig("BeaconUpgraded(address)")
	// RoleGranted(bytes32,address,address) — AccessControl
	TopicRoleGranted = topicSig("RoleGranted(bytes32,address,address)")
	// RoleRevoked(bytes32,address,address) — AccessControl
	TopicRoleRevoked = topicSig("RoleRevoked(bytes32,address,address)")
)

func topicSig(signature string) common.Hash {
	return crypto.Keccak256Hash([]byte(signature))
}

// TopicToName maps topic0 to human-readable event name for alerts.
var TopicToName = map[common.Hash]string{
	TopicUpgraded:       "Upgraded",
	TopicAdminChanged:   "AdminChanged",
	TopicBeaconUpgraded: "BeaconUpgraded",
	TopicRoleGranted:    "RoleGranted",
	TopicRoleRevoked:    "RoleRevoked",
}

// MVP topic set: Upgraded, AdminChanged, RoleGranted, RoleRevoked (no BeaconUpgraded for MVP if you want to limit).
func AllTopics() []common.Hash {
	return []common.Hash{
		TopicUpgraded,
		TopicAdminChanged,
		TopicBeaconUpgraded,
		TopicRoleGranted,
		TopicRoleRevoked,
	}
}

// MVPTopics returns only events for MVP: Upgraded, AdminChanged, RoleGranted, RoleRevoked.
func MVPTopics() []common.Hash {
	return []common.Hash{
		TopicUpgraded,
		TopicAdminChanged,
		TopicRoleGranted,
		TopicRoleRevoked,
	}
}

// EventKind identifies the event for filtering.
type EventKind string

const (
	KindUpgraded       EventKind = "Upgraded"
	KindAdminChanged   EventKind = "AdminChanged"
	KindBeaconUpgraded EventKind = "BeaconUpgraded"
	KindRoleGranted    EventKind = "RoleGranted"
	KindRoleRevoked    EventKind = "RoleRevoked"
)

func TopicToKind(t common.Hash) (EventKind, bool) {
	name, ok := TopicToName[t]
	if !ok {
		return "", false
	}
	return EventKind(name), true
}

// ContractChange represents a single indexed event for matching and delivery.
type ContractChange struct {
	ChainID       int64
	ContractAddr  common.Address
	EventName     string
	Topic0        common.Hash
	TxHash        common.Hash
	BlockNumber   uint64
	IndexInBlock  uint
	Args          []common.Hash // indexed args (topics 1+) for display
}

// NewContractChange builds from log fields. Caller must set ChainID.
func NewContractChange(contract common.Address, topic0 common.Hash, txHash common.Hash, blockNum, indexInBlock uint64, topics []common.Hash) ContractChange {
	name := TopicToName[topic0]
	if name == "" {
		name = topic0.Hex()
	}
	args := make([]common.Hash, 0, len(topics)-1)
	for i := 1; i < len(topics); i++ {
		args = append(args, topics[i])
	}
	return ContractChange{
		ContractAddr: contract,
		EventName:    name,
		Topic0:       topic0,
		TxHash:       txHash,
		BlockNumber:  blockNum,
		IndexInBlock: uint(indexInBlock),
		Args:         args,
	}
}

// BigToAddress returns common.Address from 32-byte topic (right 20 bytes).
func BigToAddress(b *big.Int) common.Address {
	if b == nil {
		return common.Address{}
	}
	return common.BigToAddress(b)
}
