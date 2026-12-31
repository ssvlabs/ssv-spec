package msgvalidation

import (
	"github.com/attestantio/go-eth2-client/spec/phase0"

	"github.com/ssvlabs/ssv-spec/p2p/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/p2p/validation"
	"github.com/ssvlabs/ssv-spec/types"
)

// The proposals arrive this many milliseconds into the slot: just after the role's consensus starts, so within
// its first round. The sync committee contribution's starts with the aggregator's.
const (
	committeeFirstRound  = 4000
	aggregatorFirstRound = 7000
)

// FullDataSize tests the limit on the full data of a consensus message: the size of its role's largest value
// (types.MaxFullDataSize). A proposal with full data of that size is accepted, and one a byte over is ignored,
// for a Gloas slot and for one before it.
//
// Message validation does not decode the full data, so the tests' is zeros. Each proposal is the first round's,
// by its leader. The proposer has no test: its limit is FullData's own, which no message that decodes exceeds.
func FullDataSize() *MultiSpecTest {
	proposal := func(role types.RunnerRole, slot phase0.Slot, size int) *types.SignedSSVMessage {
		return consensusMessage(role, leader(slot), slot, make([]byte, size))
	}
	inSyncCommittee := Duties{SyncCommitteePeriods: []uint64{syncCommitteePeriod}}

	return NewMultiSpecTest(
		"msg validation full data size",
		testdoc.MsgValidationFullDataSizeDoc,
		[]*SpecTest{
			{
				Name: "committee at the limit",
				Messages: []*ReceivedMessage{
					received(proposal(types.RoleCommittee, dutySlot, types.MaxCommitteeValueSize), "peer-1", dutySlot, committeeFirstRound),
				},
			},
			{
				Name: "committee over the limit",
				Messages: []*ReceivedMessage{
					received(proposal(types.RoleCommittee, dutySlot, types.MaxCommitteeValueSize+1), "peer-1", dutySlot, committeeFirstRound).
						ignored(validation.ErrFullDataTooBig),
				},
			},
			{
				Name: "committee over the limit, slot before gloas",
				Messages: []*ReceivedMessage{
					received(proposal(types.RoleCommittee, forkSlot-1, types.MaxCommitteeValueSize+1), "peer-1", forkSlot-1, committeeFirstRound).
						ignored(validation.ErrFullDataTooBig),
				},
			},
			{
				Name: "aggregator at the limit",
				Messages: []*ReceivedMessage{
					received(proposal(types.RoleAggregator, dutySlot, types.MaxAggregatorValueSize), "peer-1", dutySlot, aggregatorFirstRound),
				},
			},
			{
				Name: "aggregator over the limit",
				Messages: []*ReceivedMessage{
					received(proposal(types.RoleAggregator, dutySlot, types.MaxAggregatorValueSize+1), "peer-1", dutySlot, aggregatorFirstRound).
						ignored(validation.ErrFullDataTooBig),
				},
			},
			{
				Name:   "sync committee contribution at the limit",
				Duties: inSyncCommittee,
				Messages: []*ReceivedMessage{
					received(proposal(types.RoleSyncCommitteeContribution, dutySlot, types.MaxSyncCommitteeContributionValueSize), "peer-1", dutySlot, aggregatorFirstRound),
				},
			},
			{
				Name:   "sync committee contribution over the limit",
				Duties: inSyncCommittee,
				Messages: []*ReceivedMessage{
					received(proposal(types.RoleSyncCommitteeContribution, dutySlot, types.MaxSyncCommitteeContributionValueSize+1), "peer-1", dutySlot, aggregatorFirstRound).
						ignored(validation.ErrFullDataTooBig),
				},
			},
		},
	)
}
