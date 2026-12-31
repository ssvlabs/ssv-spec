package msgvalidation

import (
	"github.com/ssvlabs/ssv-spec/p2p/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/p2p/validation"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// SyncCommitteeContributionPartialSigs tests the most partial signatures that a message of the sync committee
// contribution may hold, for both of the role's types: 13, one per sync committee index a validator can hold
// (validation.MaxSyncCommitteeContributionPartialSigs).
func SyncCommitteeContributionPartialSigs() *MultiSpecTest {
	// withPartialSigs returns a message of the type that holds one partial signature count times. Message
	// validation does not read what a partial signature is over.
	withPartialSigs := func(msgType types.PartialSigMsgType, count int) *types.SignedSSVMessage {
		partialSig := testingutils.PreConsensusContributionProofMsg(keySet().Shares[1], keySet().Shares[1], 1, 1).Messages[0]
		partialSigs := &types.PartialSignatureMessages{Type: msgType, Slot: dutySlot}
		for i := 0; i < count; i++ {
			partialSigs.Messages = append(partialSigs.Messages, partialSig)
		}
		return partialSigMessage(types.RoleSyncCommitteeContribution, 1, partialSigs)
	}
	duties := Duties{SyncCommitteePeriods: []uint64{syncCommitteePeriod}}

	return NewMultiSpecTest(
		"msg validation sync committee contribution partial signatures",
		testdoc.MsgValidationSyncCommitteeContributionPartialSigsDoc,
		[]*SpecTest{
			{
				Name:   "13 contribution proofs",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(withPartialSigs(types.ContributionProofs, 13), "peer-1", dutySlot, onTime),
				},
			},
			{
				Name:   "14 contribution proofs",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(withPartialSigs(types.ContributionProofs, 14), "peer-1", dutySlot, onTime).
						rejected(validation.ErrTooManyPartialSigs),
				},
			},
			{
				Name:   "13 post-consensus partial signatures",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(withPartialSigs(types.PostConsensusPartialSig, 13), "peer-1", dutySlot, onTime),
				},
			},
			{
				Name:   "14 post-consensus partial signatures",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(withPartialSigs(types.PostConsensusPartialSig, 14), "peer-1", dutySlot, onTime).
						rejected(validation.ErrTooManyPartialSigs),
				},
			},
		},
	)
}
