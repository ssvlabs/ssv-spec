package msgvalidation

import (
	"github.com/attestantio/go-eth2-client/spec/phase0"

	"github.com/ssvlabs/ssv-spec/p2p/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/p2p/validation"
	"github.com/ssvlabs/ssv-spec/types"
)

// RequestAuthMessages tests the shape of a builder request auth message of the proposer preferences role (SIP #94
// §7): 1 to 8 partial signatures, all of one signer and one validator index.
func RequestAuthMessages() *MultiSpecTest {
	changed := func(change func(partialSigs *types.PartialSignatureMessages)) *types.SignedSSVMessage {
		partialSigs := requestAuthPartialSigs(1, proposalSlot, 1, 2)
		change(partialSigs)
		return partialSigMessage(types.RoleProposerPreferences, 1, partialSigs)
	}
	duties := Duties{ProposalSlots: []phase0.Slot{proposalSlot}}

	return NewMultiSpecTest(
		"msg validation request auth messages",
		testdoc.MsgValidationRequestAuthMessagesDoc,
		[]*SpecTest{
			{
				Name:   "one to eight partial signatures",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(requestAuth(1, proposalSlot, 1), "peer-1", dutySlot, onTime),
					received(requestAuth(2, proposalSlot, 1, 2, 3, 4, 5, 6, 7, 8), "peer-1", dutySlot, onTime),
				},
			},
			{
				Name:   "nine partial signatures",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(requestAuth(1, proposalSlot, 1, 2, 3, 4, 5, 6, 7, 8, 9), "peer-1", dutySlot, onTime).
						rejected(validation.ErrTooManyPartialSigs),
				},
			},
			{
				Name:   "no partial signature",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(requestAuth(1, proposalSlot), "peer-1", dutySlot, onTime).rejectedWithCode(types.NoPartialSigMessagesErrorCode),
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
				Name:   "partial signatures of another signer than the message's",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(changed(func(partialSigs *types.PartialSignatureMessages) {
						partialSigs.Messages[0].Signer = 2
						partialSigs.Messages[1].Signer = 2
					}), "peer-1", dutySlot, onTime).rejectedWithCode(types.PartialSigInconsistentSignerErrorCode),
				},
			},
		},
	)
}

// RequestAuthRootBudget tests the budget of distinct signing roots of a builder request auth (SIP #94 §7): a
// signer has 8 for a proposal slot, apart from the preference's 4. A message is ignored if it adds no root, or if
// its new roots together would exceed the budget, in which case none of them is recorded. One that holds
// recorded roots and new ones within the budget is accepted.
func RequestAuthRootBudget() *MultiSpecTest {
	duties := Duties{ProposalSlots: []phase0.Slot{proposalSlot}}

	return NewMultiSpecTest(
		"msg validation request auth root budget",
		testdoc.MsgValidationRequestAuthRootBudgetDoc,
		[]*SpecTest{
			{
				Name:   "eight roots",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(requestAuth(1, proposalSlot, 1, 2, 3, 4, 5), "peer-1", dutySlot, onTime),
					// No new root, from the peer that delivered them and from another.
					received(requestAuth(1, proposalSlot, 1, 2, 3, 4, 5), "peer-1", dutySlot, onTime).ignored(validation.ErrSigningRootNotNew),
					received(requestAuth(1, proposalSlot, 3), "peer-2", dutySlot, onTime).ignored(validation.ErrSigningRootNotNew),
					// Two recorded roots and two new ones.
					received(requestAuth(1, proposalSlot, 4, 5, 6, 7), "peer-1", dutySlot, onTime),
					// Two new roots where one is left. Neither is recorded, though one alone would have fit.
					received(requestAuth(1, proposalSlot, 8, 9), "peer-1", dutySlot, onTime).ignored(validation.ErrSigningRootBudgetExceeded),
					received(requestAuth(1, proposalSlot, 8), "peer-1", dutySlot, onTime),
					received(requestAuth(1, proposalSlot, 9), "peer-1", dutySlot, onTime).ignored(validation.ErrSigningRootBudgetExceeded),
					// The budget is each signer's.
					received(requestAuth(2, proposalSlot, 9), "peer-1", dutySlot, onTime),
				},
			},
			{
				Name:   "root held twice",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(requestAuth(1, proposalSlot, 1, 2, 3, 4, 5), "peer-1", dutySlot, onTime),
					// Four partial signatures over one new root: the sixth root of the budget, where four would not fit.
					received(requestAuth(1, proposalSlot, 6, 6, 6, 6), "peer-1", dutySlot, onTime),
					received(requestAuth(1, proposalSlot, 7, 8), "peer-1", dutySlot, onTime),
					received(requestAuth(1, proposalSlot, 9), "peer-1", dutySlot, onTime).ignored(validation.ErrSigningRootBudgetExceeded),
				},
			},
			{
				Name:   "too many partial signatures and roots",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(requestAuth(1, proposalSlot, 1, 2, 3, 4, 5, 6, 7, 8, 9), "peer-1", dutySlot, onTime).
						rejected(validation.ErrTooManyPartialSigs),
					// The roots of the rejected message were not recorded: eight of them are new here.
					received(requestAuth(1, proposalSlot, 1, 2, 3, 4, 5, 6, 7, 8), "peer-1", dutySlot, onTime),
					// Rejected for its nine partial signatures, not ignored for its ninth root.
					received(requestAuth(1, proposalSlot, 1, 2, 3, 4, 5, 6, 7, 8, 9), "peer-1", dutySlot, onTime).
						rejected(validation.ErrTooManyPartialSigs),
				},
			},
			{
				Name:   "apart from the preference's budget",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(preference(1, proposalSlot, 0), "peer-1", dutySlot, onTime),
					received(preference(1, proposalSlot, 1), "peer-1", dutySlot, onTime),
					received(preference(1, proposalSlot, 2), "peer-1", dutySlot, onTime),
					received(preference(1, proposalSlot, 3), "peer-1", dutySlot, onTime),
					received(requestAuth(1, proposalSlot, 1, 2, 3, 4, 5, 6, 7, 8), "peer-1", dutySlot, onTime),
					received(preference(1, proposalSlot, 4), "peer-1", dutySlot, onTime).ignored(validation.ErrSigningRootBudgetExceeded),
					received(requestAuth(1, proposalSlot, 9), "peer-1", dutySlot, onTime).ignored(validation.ErrSigningRootBudgetExceeded),
				},
			},
		},
	)
}

// RequestAuthDuty tests that a builder request auth rides the proposer preferences duty of its proposal slot (SIP
// #94 §7): it has the preference's fork gate, window and duty assignment check.
func RequestAuthDuty() *MultiSpecTest {
	return NewMultiSpecTest(
		"msg validation request auth duty",
		testdoc.MsgValidationRequestAuthDutyDoc,
		[]*SpecTest{
			{
				Name:   "proposal slot before gloas",
				Duties: Duties{ProposalSlots: []phase0.Slot{forkSlot - 1}},
				Messages: []*ReceivedMessage{
					received(requestAuth(1, forkSlot-1, 1), "peer-1", forkSlot-slotsPerEpoch, onTime).
						rejectedWithCode(types.SSVMessageInvalidRoleErrorCode),
				},
			},
			{
				Name:   "before the previous epoch, then at its start",
				Duties: Duties{ProposalSlots: []phase0.Slot{proposalSlot}},
				Messages: []*ReceivedMessage{
					received(requestAuth(1, proposalSlot, 1), "peer-1", forkSlot, -offEdge).ignored(validation.ErrEarlyMessage),
					received(requestAuth(1, proposalSlot, 1), "peer-1", forkSlot, 0),
				},
			},
			{
				Name:   "after the 2 slots",
				Duties: Duties{ProposalSlots: []phase0.Slot{proposalSlot}},
				Messages: []*ReceivedMessage{
					received(requestAuth(1, proposalSlot, 1), "peer-1", proposalSlot+2, offEdge).ignored(validation.ErrLateMessage),
				},
			},
			{
				Name:   "no assignment in the epoch",
				Duties: Duties{},
				Messages: []*ReceivedMessage{
					received(requestAuth(1, proposalSlot, 1), "peer-1", dutySlot, onTime).ignored(validation.ErrNoDuty),
				},
			},
			{
				Name:   "before the preference",
				Duties: Duties{ProposalSlots: []phase0.Slot{proposalSlot}},
				Messages: []*ReceivedMessage{
					// A request auth needs no preference before it, and takes none of its budget.
					received(requestAuth(1, proposalSlot, 1), "peer-1", dutySlot, onTime),
					received(preference(1, proposalSlot, 0), "peer-1", dutySlot, onTime),
				},
			},
		},
	)
}
