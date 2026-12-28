package validation

import (
	"fmt"

	"github.com/ssvlabs/ssv-spec/types"
)

// ValidateFullDataSize checks that a consensus message's full data is no larger than its role's largest value
// (types.MaxFullDataSize). FullData's own limit is the proposer's, so without the rule a message of any other
// role could carry megabytes for every node on its topic to hash and relay.
//
// A message that fails the rule is ignored, at every slot. It is not rejected, though the message itself shows
// the fault: nodes from before the rule still relay such messages, and a reject would lower their score.
//
// A role that decides no value has no limit: its consensus messages are invalid whatever they carry.
func ValidateFullDataSize(msg *types.SignedSSVMessage) error {
	limit, ok := types.MaxFullDataSize(msg.SSVMessage.GetID().GetRoleType())
	if !ok {
		return nil
	}
	if len(msg.FullData) > limit {
		return fmt.Errorf("full data of %d bytes is over the role's limit of %d", len(msg.FullData), limit)
	}
	return nil
}
