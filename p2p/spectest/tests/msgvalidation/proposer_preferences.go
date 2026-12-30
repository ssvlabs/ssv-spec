package msgvalidation

import (
	"github.com/attestantio/go-eth2-client/spec/phase0"

	"github.com/ssvlabs/ssv-spec/p2p/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/p2p/validation"
	"github.com/ssvlabs/ssv-spec/types"
)

// proposalSlot is the proposal slot of most of the proposer preferences tests. It is in the epoch after the
// fork's, so its window opens at the fork epoch's start, and dutySlot is within it.
const proposalSlot = dutySlot + slotsPerEpoch

// ProposerPreferencesMessages tests which messages the proposer preferences role admits (SIP #94 §7): no
// consensus message, and of the preference's type one partial signature per message.
func ProposerPreferencesMessages() *MultiSpecTest {
	ofType := func(msgType types.PartialSigMsgType) *types.SignedSSVMessage {
		partialSigs := preferencePartialSigs(1, proposalSlot, 0)
		partialSigs.Type = msgType
		return partialSigMessage(types.RoleProposerPreferences, 1, partialSigs)
	}
	withPartialSigs := func(count int) *types.SignedSSVMessage {
		partialSigs := preferencePartialSigs(1, proposalSlot, 0)
		partialSig := partialSigs.Messages[0]
		partialSigs.Messages = nil
		for i := 0; i < count; i++ {
			partialSigs.Messages = append(partialSigs.Messages, partialSig)
		}
		return partialSigMessage(types.RoleProposerPreferences, 1, partialSigs)
	}
	duties := Duties{ProposalSlots: []phase0.Slot{proposalSlot}}

	return NewMultiSpecTest(
		"msg validation proposer preferences messages",
		testdoc.MsgValidationProposerPreferencesMessagesDoc,
		[]*SpecTest{
			{
				Name:   "preference of each operator",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(preference(1, proposalSlot, 0), "peer-1", dutySlot, onTime),
					received(preference(2, proposalSlot, 0), "peer-1", dutySlot, onTime),
					received(preference(3, proposalSlot, 0), "peer-2", dutySlot, onTime),
				},
			},
			{
				Name:   "consensus message",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(consensusMessage(types.RoleProposerPreferences, leader(proposalSlot), proposalSlot, []byte{1}), "peer-1", proposalSlot, onTime).
						rejected(validation.ErrUnexpectedConsensusMessage),
				},
			},
			{
				Name:   "partial signature type of another role",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(ofType(types.PostConsensusPartialSig), "peer-1", dutySlot, onTime).
						rejected(validation.ErrPartialSigTypeRoleMismatch),
					received(ofType(types.RandaoPartialSig), "peer-1", dutySlot, onTime).
						rejected(validation.ErrPartialSigTypeRoleMismatch),
					received(ofType(types.PTCAttesterPartialSig), "peer-1", dutySlot, onTime).
						rejected(validation.ErrPartialSigTypeRoleMismatch),
				},
			},
			{
				Name:   "no partial signature",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(withPartialSigs(0), "peer-1", dutySlot, onTime).rejectedWithCode(types.NoPartialSigMessagesErrorCode),
				},
			},
			{
				Name:   "two partial signatures",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(withPartialSigs(2), "peer-1", dutySlot, onTime).rejected(validation.ErrTooManyPartialSigs),
				},
			},
		},
	)
}

// ProposerPreferencesFork tests the fork gate of the proposer preferences role (SIP #94 §7): a message for a
// proposal slot before Gloas is rejected. The gate reads the message's slot, not the time: the preferences that
// are sent before the fork, for the proposal slots of the first Gloas epoch, pass it.
func ProposerPreferencesFork() *MultiSpecTest {
	return NewMultiSpecTest(
		"msg validation proposer preferences fork",
		testdoc.MsgValidationProposerPreferencesForkDoc,
		[]*SpecTest{
			{
				Name:   "proposal slot before gloas",
				Duties: Duties{ProposalSlots: []phase0.Slot{forkSlot - 1}},
				Messages: []*ReceivedMessage{
					received(preference(1, forkSlot-1, 0), "peer-1", forkSlot-slotsPerEpoch, onTime).
						rejectedWithCode(types.SSVMessageInvalidRoleErrorCode),
				},
			},
			{
				Name:   "sent before the fork for the first gloas epoch",
				Duties: Duties{ProposalSlots: []phase0.Slot{forkSlot, dutySlot}},
				Messages: []*ReceivedMessage{
					received(preference(1, forkSlot, 0), "peer-1", forkSlot-slotsPerEpoch, onTime),
					received(preference(1, dutySlot, 0), "peer-1", forkSlot-1, onTime),
				},
			},
		},
	)
}

// ProposerPreferencesArrival tests the window in which a proposer preference is taken (SIP #94 §7): from the
// start of the epoch before its proposal slot's (MIN_SEED_LOOKAHEAD), when the proposer becomes known, to 2 slots
// past the proposal slot.
func ProposerPreferencesArrival() *MultiSpecTest {
	duties := Duties{ProposalSlots: []phase0.Slot{proposalSlot}}

	return NewMultiSpecTest(
		"msg validation proposer preferences arrival",
		testdoc.MsgValidationProposerPreferencesArrivalDoc,
		[]*SpecTest{
			{
				Name:   "before the previous epoch, then at its start",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(preference(1, proposalSlot, 0), "peer-1", forkSlot, -offEdge).ignored(validation.ErrEarlyMessage),
					// The ignored message was not recorded: the same one is accepted in time.
					received(preference(1, proposalSlot, 0), "peer-1", forkSlot, 0),
				},
			},
			{
				Name:   "two epochs before",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(preference(1, proposalSlot, 0), "peer-1", proposalSlot-2*slotsPerEpoch, onTime).ignored(validation.ErrEarlyMessage),
				},
			},
			{
				Name:   "up to 2 slots past the proposal slot",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(preference(1, proposalSlot, 0), "peer-1", proposalSlot-1, onTime),
					received(preference(2, proposalSlot, 0), "peer-1", proposalSlot, onTime),
					received(preference(3, proposalSlot, 0), "peer-1", proposalSlot+1, slotMillis-offEdge),
				},
			},
			{
				Name:   "after the 2 slots",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(preference(1, proposalSlot, 0), "peer-1", proposalSlot+2, offEdge).ignored(validation.ErrLateMessage),
				},
			},
		},
	)
}

// ProposerPreferencesDuty tests the duty assignment check of the proposer preferences role (SIP #94 §7): the
// validator must hold a proposer assignment at the proposal slot, once the node knows the proposers of the
// slot's epoch.
func ProposerPreferencesDuty() *MultiSpecTest {
	return NewMultiSpecTest(
		"msg validation proposer preferences duty",
		testdoc.MsgValidationProposerPreferencesDutyDoc,
		[]*SpecTest{
			{
				Name:   "no assignment in the epoch",
				Duties: Duties{},
				Messages: []*ReceivedMessage{
					received(preference(1, proposalSlot, 0), "peer-1", dutySlot, onTime).ignored(validation.ErrNoDuty),
				},
			},
			{
				Name:   "assignment at another slot",
				Duties: Duties{ProposalSlots: []phase0.Slot{proposalSlot + 1}},
				Messages: []*ReceivedMessage{
					received(preference(1, proposalSlot, 0), "peer-1", dutySlot, onTime).ignored(validation.ErrNoDuty),
				},
			},
			{
				Name:   "proposers of the epoch not known",
				Duties: Duties{UnknownProposerEpochs: []phase0.Epoch{forkEpoch + 1}},
				Messages: []*ReceivedMessage{
					received(preference(1, proposalSlot, 0), "peer-1", dutySlot, onTime),
				},
			},
		},
	)
}

// ProposerPreferencesSlotOrder tests that the proposer preferences role is exempt from the rule that a signer
// does not go back to an earlier slot (SIP #94 §7): a signer holds the duties of its whole lookahead at once.
func ProposerPreferencesSlotOrder() *MultiSpecTest {
	return NewMultiSpecTest(
		"msg validation proposer preferences slot order",
		testdoc.MsgValidationProposerPreferencesSlotOrderDoc,
		[]*SpecTest{
			{
				Name:   "earlier proposal slot after a later one",
				Duties: Duties{ProposalSlots: []phase0.Slot{proposalSlot, proposalSlot + 3}},
				Messages: []*ReceivedMessage{
					received(preference(1, proposalSlot+3, 0), "peer-1", dutySlot, onTime),
					received(preference(1, proposalSlot, 0), "peer-1", dutySlot, onTime),
				},
			},
		},
	)
}

// ProposerPreferencesDutiesPerEpoch tests the duty limit of the proposer preferences role (SIP #94 §7): a signer's
// messages may be for every slot of an epoch, as a validator proposes at most once per slot. The limit counts
// slots, so no signer can exceed it, and a second message for a slot adds no duty.
func ProposerPreferencesDutiesPerEpoch() *MultiSpecTest {
	firstSlot := forkSlot + slotsPerEpoch
	duties := Duties{}
	messages := []*ReceivedMessage{}
	for slot := firstSlot; slot < firstSlot+slotsPerEpoch; slot++ {
		duties.ProposalSlots = append(duties.ProposalSlots, slot)
		messages = append(messages, received(preference(1, slot, 0), "peer-1", dutySlot, onTime))
	}
	// Another preference and a request auth for a slot that is counted.
	messages = append(messages,
		received(preference(1, firstSlot, 1), "peer-1", dutySlot, onTime),
		received(requestAuth(1, firstSlot+1, 1), "peer-1", dutySlot, onTime),
	)

	return NewMultiSpecTest(
		"msg validation proposer preferences duties per epoch",
		testdoc.MsgValidationProposerPreferencesDutiesPerEpochDoc,
		[]*SpecTest{
			{
				Name:     "every slot of an epoch",
				Duties:   duties,
				Messages: messages,
			},
		},
	)
}

// ProposerPreferencesRootBudget tests the budget of distinct signing roots of a preference (SIP #94 §7): a signer
// has 4 for a proposal slot. A message whose root is recorded is ignored whichever peer delivers it, and so is
// one with a fifth root. A root is recorded only when its message is accepted, and for as long as the proposal
// slot's messages are taken.
func ProposerPreferencesRootBudget() *MultiSpecTest {
	duties := Duties{ProposalSlots: []phase0.Slot{proposalSlot, proposalSlot + 1}}

	return NewMultiSpecTest(
		"msg validation proposer preferences root budget",
		testdoc.MsgValidationProposerPreferencesRootBudgetDoc,
		[]*SpecTest{
			{
				Name:   "four roots",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(preference(1, proposalSlot, 0), "peer-1", dutySlot, onTime),
					// A recorded root, from the peer that delivered it and from another.
					received(preference(1, proposalSlot, 0), "peer-1", dutySlot, onTime).ignored(validation.ErrSigningRootNotNew),
					received(preference(1, proposalSlot, 0), "peer-2", dutySlot, onTime).ignored(validation.ErrSigningRootNotNew),
					received(preference(1, proposalSlot, 1), "peer-1", dutySlot, onTime),
					received(preference(1, proposalSlot, 2), "peer-2", dutySlot, onTime),
					received(preference(1, proposalSlot, 3), "peer-1", dutySlot, onTime),
					// A fifth root. It is not recorded, so it stays a new root over the budget.
					received(preference(1, proposalSlot, 4), "peer-1", dutySlot, onTime).ignored(validation.ErrSigningRootBudgetExceeded),
					received(preference(1, proposalSlot, 4), "peer-1", dutySlot, onTime).ignored(validation.ErrSigningRootBudgetExceeded),
					// The budget is each signer's.
					received(preference(2, proposalSlot, 4), "peer-1", dutySlot, onTime),
					// And each proposal slot's.
					received(preference(1, proposalSlot+1, 4), "peer-1", dutySlot, onTime),
				},
			},
			{
				Name:   "root of an ignored message",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(preference(1, proposalSlot, 3), "peer-1", forkSlot, -offEdge).ignored(validation.ErrEarlyMessage),
					received(preference(1, proposalSlot, 0), "peer-1", dutySlot, onTime),
					received(preference(1, proposalSlot, 1), "peer-1", dutySlot, onTime),
					received(preference(1, proposalSlot, 2), "peer-1", dutySlot, onTime),
					// The early message's root was not recorded: it is the fourth here.
					received(preference(1, proposalSlot, 3), "peer-1", dutySlot, onTime),
					received(preference(1, proposalSlot, 4), "peer-1", dutySlot, onTime).ignored(validation.ErrSigningRootBudgetExceeded),
				},
			},
			{
				Name:   "recorded root from the window's start to its end",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(preference(1, proposalSlot, 0), "peer-1", forkSlot, 0),
					received(preference(1, proposalSlot, 0), "peer-2", proposalSlot+1, slotMillis-offEdge).ignored(validation.ErrSigningRootNotNew),
				},
			},
		},
	)
}
