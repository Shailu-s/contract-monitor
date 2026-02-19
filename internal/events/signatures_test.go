package events

import (
	"testing"

	"github.com/ethereum/go-ethereum/common"
)

func TestTopicSignatures(t *testing.T) {
	// Upgraded(address) is standard ERC1967
	if TopicUpgraded == (common.Hash{}) {
		t.Fatal("TopicUpgraded is zero")
	}
	if TopicToName[TopicUpgraded] != "Upgraded" {
		t.Errorf("TopicToName[TopicUpgraded] = %s", TopicToName[TopicUpgraded])
	}
	for _, topic := range MVPTopics() {
		if name, ok := TopicToName[topic]; !ok || name == "" {
			t.Errorf("MVP topic %x has no name", topic)
		}
	}
}

func TestTopicToKind(t *testing.T) {
	kind, ok := TopicToKind(TopicRoleGranted)
	if !ok || kind != KindRoleGranted {
		t.Errorf("TopicToKind(RoleGranted) = %q, %v", kind, ok)
	}
	_, ok = TopicToKind(common.Hash{})
	if ok {
		t.Error("expected !ok for unknown topic")
	}
}
