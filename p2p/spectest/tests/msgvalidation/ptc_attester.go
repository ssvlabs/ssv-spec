package msgvalidation

import (
	"github.com/attestantio/go-eth2-client/spec/phase0"

	"github.com/ssvlabs/ssv-spec/p2p/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/p2p/validation"
	"github.com/ssvlabs/ssv-spec/types"
)

// PTCAttesterMessages tests which messages the PTC attester role admits (SIP #94 §7): one partial signature of
// its own type, and no consensus message.
func PTCAttesterMessages() *MultiSpecTest {
	ofType := func(msgType types.PartialSigMsgType) *types.SignedSSVMessage {
		partialSigs := ptcPartialSigs(1, dutySlot)
		partialSigs.Type = msgType
		return partialSigMessage(types.RolePTCAttester, 1, partialSigs)
	}
	withPartialSigs := func(count int) *types.SignedSSVMessage {
		partialSigs := ptcPartialSigs(1, dutySlot)
		partialSig := partialSigs.Messages[0]
		partialSigs.Messages = nil
		for i := 0; i < count; i++ {
			partialSigs.Messages = append(partialSigs.Messages, partialSig)
		}
		return partialSigMessage(types.RolePTCAttester, 1, partialSigs)
	}
	duties := Duties{PTCSlots: []phase0.Slot{dutySlot}}

	return NewMultiSpecTest(
		"msg validation ptc attester messages",
		testdoc.MsgValidationPTCAttesterMessagesDoc,
		[]*SpecTest{
			{
				Name:   "partial signature of each operator",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(ptc(1, dutySlot), "peer-1", dutySlot, onTime),
					received(ptc(2, dutySlot), "peer-1", dutySlot, onTime),
					received(ptc(3, dutySlot), "peer-2", dutySlot, onTime),
				},
			},
			{
				Name:   "consensus message",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(consensusMessage(types.RolePTCAttester, leader(dutySlot), dutySlot, []byte{1}), "peer-1", dutySlot, onTime).
						rejected(validation.ErrUnexpectedConsensusMessage),
				},
			},
			{
				Name:   "partial signature type of another role",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(ofType(types.PostConsensusPartialSig), "peer-1", dutySlot, onTime).
						rejected(validation.ErrPartialSigTypeRoleMismatch),
					received(ofType(types.ProposerPreferencesPartialSig), "peer-1", dutySlot, onTime).
						rejected(validation.ErrPartialSigTypeRoleMismatch),
					received(ofType(types.RequestAuthPartialSig), "peer-1", dutySlot, onTime).
						rejected(validation.ErrPartialSigTypeRoleMismatch),
				},
			},
			{
				Name:   "unknown partial signature type",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(ofType(6), "peer-1", dutySlot, onTime).rejected(validation.ErrUnknownPartialSigType),
					received(ofType(10), "peer-1", dutySlot, onTime).rejected(validation.ErrUnknownPartialSigType),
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

// PTCAttesterFork tests the fork gate of the PTC attester role (SIP #94 §7): a message for a slot before Gloas
// is rejected, as the duty does not exist there.
func PTCAttesterFork() *MultiSpecTest {
	return NewMultiSpecTest(
		"msg validation ptc attester fork",
		testdoc.MsgValidationPTCAttesterForkDoc,
		[]*SpecTest{
			{
				Name:   "last slot before gloas",
				Duties: Duties{PTCSlots: []phase0.Slot{forkSlot - 1}},
				Messages: []*ReceivedMessage{
					received(ptc(1, forkSlot-1), "peer-1", forkSlot-1, onTime).rejectedWithCode(types.SSVMessageInvalidRoleErrorCode),
				},
			},
			{
				Name:   "first gloas slot",
				Duties: Duties{PTCSlots: []phase0.Slot{forkSlot}},
				Messages: []*ReceivedMessage{
					received(ptc(1, forkSlot), "peer-1", forkSlot, onTime),
				},
			},
		},
	)
}

// PTCAttesterArrival tests the window in which a PTC partial signature is taken (SIP #94 §7): from its slot's
// start, with no earliness allowance, and for 3 slots.
func PTCAttesterArrival() *MultiSpecTest {
	duties := Duties{PTCSlots: []phase0.Slot{dutySlot}}

	return NewMultiSpecTest(
		"msg validation ptc attester arrival",
		testdoc.MsgValidationPTCAttesterArrivalDoc,
		[]*SpecTest{
			{
				Name:   "before the slot, then at its start",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(ptc(1, dutySlot), "peer-1", dutySlot, -offEdge).ignored(validation.ErrEarlyMessage),
					// The ignored message was not recorded: the same one is accepted in time.
					received(ptc(1, dutySlot), "peer-1", dutySlot, 0),
				},
			},
			{
				Name:   "an epoch before the slot",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(ptc(1, dutySlot), "peer-1", dutySlot-slotsPerEpoch, onTime).ignored(validation.ErrEarlyMessage),
				},
			},
			{
				Name:   "in the last of the 3 slots",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(ptc(1, dutySlot), "peer-1", dutySlot+2, slotMillis-offEdge),
				},
			},
			{
				Name:   "after the 3 slots",
				Duties: duties,
				Messages: []*ReceivedMessage{
					received(ptc(1, dutySlot), "peer-1", dutySlot+3, offEdge).ignored(validation.ErrLateMessage),
				},
			},
		},
	)
}

// PTCAttesterDuty tests the duty assignment check of the PTC attester role (SIP #94 §7): the message's validator
// must hold a PTC assignment at the message's slot, once the node knows the duties of the slot's epoch.
func PTCAttesterDuty() *MultiSpecTest {
	return NewMultiSpecTest(
		"msg validation ptc attester duty",
		testdoc.MsgValidationPTCAttesterDutyDoc,
		[]*SpecTest{
			{
				Name:   "no assignment in the epoch",
				Duties: Duties{},
				Messages: []*ReceivedMessage{
					received(ptc(1, dutySlot), "peer-1", dutySlot, onTime).ignored(validation.ErrNoDuty),
				},
			},
			{
				Name:   "assignment at another slot",
				Duties: Duties{PTCSlots: []phase0.Slot{dutySlot + 1}},
				Messages: []*ReceivedMessage{
					received(ptc(1, dutySlot), "peer-1", dutySlot, onTime).ignored(validation.ErrNoDuty),
				},
			},
			{
				Name:   "assignment of another validator",
				Duties: Duties{PTCSlots: []phase0.Slot{dutySlot}, SecondValidator: secondValidator()},
				Messages: []*ReceivedMessage{
					received(ptcSecond(1, dutySlot), "peer-1", dutySlot, onTime).ignored(validation.ErrNoDuty),
				},
			},
			{
				Name:   "duties of the epoch not known",
				Duties: Duties{UnknownPTCEpochs: []phase0.Epoch{forkEpoch}},
				Messages: []*ReceivedMessage{
					received(ptc(1, dutySlot), "peer-1", dutySlot, onTime),
				},
			},
		},
	)
}

// PTCAttesterRepeat tests that a signer has one PTC partial signature message per slot (SIP #94 §7). A second is
// rejected from the peer that delivered the first, and ignored from any other peer, which cannot know that the
// first already arrived. That holds for as long as the slot's messages are taken.
//
// The slot is an epoch past the fork's. Within the fork epoch a validator may ignore a peer's repeat instead: a
// node that changes its gossip message IDs at the fork can get a message twice from the same peer.
//
// No second message arrives after the slot's window. A node may by then have dropped what the signer sent for the
// slot, and one that has sees a late message only.
func PTCAttesterRepeat() *MultiSpecTest {
	slot := dutySlot + slotsPerEpoch

	return NewMultiSpecTest(
		"msg validation ptc attester repeat",
		testdoc.MsgValidationPTCAttesterRepeatDoc,
		[]*SpecTest{
			{
				Name:   "second message of a signer",
				Duties: Duties{PTCSlots: []phase0.Slot{slot}},
				Messages: []*ReceivedMessage{
					received(ptc(1, slot), "peer-1", slot, onTime),
					received(ptcOther(1, slot), "peer-1", slot, onTime).rejected(validation.ErrPartialSigTypeCount),
					received(ptcOther(1, slot), "peer-2", slot, onTime).ignored(validation.ErrPartialSigAlreadyReceived),
					received(ptc(1, slot), "peer-2", slot, onTime).ignored(validation.ErrPartialSigAlreadyReceived),
					// Another signer's first.
					received(ptc(2, slot), "peer-2", slot, onTime),
				},
			},
			{
				Name:   "second message at the end of the window",
				Duties: Duties{PTCSlots: []phase0.Slot{slot}},
				Messages: []*ReceivedMessage{
					received(ptc(1, slot), "peer-1", slot, onTime),
					received(ptcOther(1, slot), "peer-1", slot+2, slotMillis-offEdge).rejected(validation.ErrPartialSigTypeCount),
				},
			},
		},
	)
}

// PTCAttesterDutiesPerEpoch tests the duty limit of the PTC attester role (SIP #94 §7): a signer's messages may
// be for 2 slots of an epoch.
func PTCAttesterDutiesPerEpoch() *MultiSpecTest {
	return NewMultiSpecTest(
		"msg validation ptc attester duties per epoch",
		testdoc.MsgValidationPTCAttesterDutiesPerEpochDoc,
		[]*SpecTest{
			{
				Name:   "third slot of an epoch",
				Duties: Duties{PTCSlots: []phase0.Slot{dutySlot, dutySlot + 1, dutySlot + 2, dutySlot + slotsPerEpoch}},
				Messages: []*ReceivedMessage{
					received(ptc(1, dutySlot), "peer-1", dutySlot, onTime),
					received(ptc(1, dutySlot+1), "peer-1", dutySlot+1, onTime),
					received(ptc(1, dutySlot+2), "peer-1", dutySlot+2, onTime).ignored(validation.ErrTooManyDutiesPerEpoch),
					// The limit is each signer's.
					received(ptc(2, dutySlot+2), "peer-1", dutySlot+2, onTime),
					// And each epoch's.
					received(ptc(1, dutySlot+slotsPerEpoch), "peer-1", dutySlot+slotsPerEpoch, onTime),
				},
			},
		},
	)
}

// PTCAttesterSlotAdvanced tests that a signer of the PTC attester role does not go back to an earlier slot: once
// it sent a message for a slot, one for a slot before it is ignored.
func PTCAttesterSlotAdvanced() *MultiSpecTest {
	return NewMultiSpecTest(
		"msg validation ptc attester slot advanced",
		testdoc.MsgValidationPTCAttesterSlotAdvancedDoc,
		[]*SpecTest{
			{
				Name:   "earlier slot after a later one",
				Duties: Duties{PTCSlots: []phase0.Slot{dutySlot, dutySlot + 1}},
				Messages: []*ReceivedMessage{
					received(ptc(1, dutySlot+1), "peer-1", dutySlot+1, onTime),
					received(ptc(1, dutySlot), "peer-1", dutySlot+1, onTime).ignored(validation.ErrSlotAlreadyAdvanced),
					// Another signer has not advanced.
					received(ptc(2, dutySlot), "peer-1", dutySlot+1, onTime),
				},
			},
		},
	)
}
