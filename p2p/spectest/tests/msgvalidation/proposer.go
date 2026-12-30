package msgvalidation

import (
	"github.com/attestantio/go-eth2-client/spec/phase0"

	"github.com/ssvlabs/ssv-spec/p2p/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/p2p/validation"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// ProposerPostConsensus tests the shape of the proposer's post-consensus message at a Gloas slot (SIP #94 §7): up
// to two partial signatures, the block's and the execution payload envelope's, of one signer and one validator
// index. The message before consensus keeps its one partial signature, and so does a post-consensus message for a
// slot before Gloas, whenever it arrives.
func ProposerPostConsensus() *MultiSpecTest {
	postConsensus := func(operator types.OperatorID) *types.PartialSignatureMessages {
		return testingutils.PostConsensusProposerMsgV(keySet().Shares[operator], operator, gloas.DataVersionGloas)
	}
	changed := func(change func(partialSigs *types.PartialSignatureMessages)) *types.SignedSSVMessage {
		partialSigs := postConsensus(1)
		change(partialSigs)
		return partialSigMessage(types.RoleProposer, 1, partialSigs)
	}
	duties := Duties{ProposalSlots: []phase0.Slot{dutySlot}}

	return NewMultiSpecTest(
		"msg validation proposer post consensus",
		testdoc.MsgValidationProposerPostConsensusDoc,
		[]*SpecTest{
			{
				Name:   "block and envelope",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(partialSigMessage(types.RoleProposer, 1, postConsensus(1)), "peer-1", dutySlot, onTime),
				},
			},
			{
				Name:   "block only",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(changed(func(partialSigs *types.PartialSignatureMessages) {
						partialSigs.Messages = partialSigs.Messages[:1]
					}), "peer-1", dutySlot, onTime),
				},
			},
			{
				Name:   "three partial signatures",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(changed(func(partialSigs *types.PartialSignatureMessages) {
						partialSigs.Messages = append(partialSigs.Messages, partialSigs.Messages[0])
					}), "peer-1", dutySlot, onTime).rejected(validation.ErrTooManyPartialSigs),
				},
			},
			{
				Name:   "two validator indices",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(changed(func(partialSigs *types.PartialSignatureMessages) {
						partialSigs.Messages[1].ValidatorIndex++
					}), "peer-1", dutySlot, onTime).rejected(validation.ErrInconsistentValidatorIndex),
				},
			},
			{
				Name:   "two signers",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(changed(func(partialSigs *types.PartialSignatureMessages) {
						partialSigs.Messages[1].Signer = 2
					}), "peer-1", dutySlot, onTime).rejectedWithCode(types.InconsistentSignersErrorCode),
				},
			},
			{
				Name:   "two randao partial signatures",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(partialSigMessage(types.RoleProposer, 1,
						testingutils.PreConsensusRandaoTooManyRootsMsgV(keySet().Shares[1], 1, gloas.DataVersionGloas)),
						"peer-1", dutySlot, 0).rejected(validation.ErrTooManyPartialSigs),
				},
			},
			{
				Name:   "two partial signatures for a slot before gloas",
				Duties: Duties{ProposalSlots: []phase0.Slot{forkSlot - 1}},
				Messages: []*ReceivedMessage{
					received(changed(func(partialSigs *types.PartialSignatureMessages) {
						partialSigs.Slot = forkSlot - 1
					}), "peer-1", forkSlot-1, onTime).rejected(validation.ErrTooManyPartialSigs),
				},
			},
			{
				Name:   "two partial signatures for a slot before gloas, received after the fork",
				Duties: Duties{ProposalSlots: []phase0.Slot{forkSlot - 1}},
				Messages: []*ReceivedMessage{
					received(changed(func(partialSigs *types.PartialSignatureMessages) {
						partialSigs.Slot = forkSlot - 1
					}), "peer-1", forkSlot, onTime).rejected(validation.ErrTooManyPartialSigs),
				},
			},
		},
	)
}
