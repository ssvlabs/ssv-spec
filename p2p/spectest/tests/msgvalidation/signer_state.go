package msgvalidation

import (
	"github.com/attestantio/go-eth2-client/spec/phase0"

	"github.com/ssvlabs/ssv-spec/p2p/spectest/testdoc"
)

// SignerState tests that what a signer sent is kept apart for each validator and for each of its roles: SIP #94
// §7 counts by message ID and signer. An operator signs for every validator of its committee, and for each
// validator's PTC attestations and proposer preferences.
func SignerState() *MultiSpecTest {
	return NewMultiSpecTest(
		"msg validation signer state",
		testdoc.MsgValidationSignerStateDoc,
		[]*SpecTest{
			{
				Name:   "two roles of one validator",
				Duties: Duties{PTCSlots: []phase0.Slot{dutySlot, dutySlot + 1}, ProposalSlots: []phase0.Slot{proposalSlot + 8}},
				Messages: []*ReceivedMessage{
					received(ptc(1, dutySlot), "peer-1", dutySlot, onTime),
					// A preference for a later slot does not advance the signer's PTC attestations.
					received(preference(1, proposalSlot+8, 0), "peer-1", dutySlot, onTime),
					received(ptc(1, dutySlot+1), "peer-1", dutySlot+1, onTime),
				},
			},
			{
				Name:   "two validators of one committee",
				Duties: Duties{PTCSlots: []phase0.Slot{dutySlot}, SecondValidator: secondValidator(dutySlot)},
				Messages: []*ReceivedMessage{
					received(ptc(1, dutySlot), "peer-1", dutySlot, onTime),
					// The signer's first message for the second validator, not its second for the slot.
					received(ptcSecond(1, dutySlot), "peer-1", dutySlot, onTime),
				},
			},
			{
				Name:   "two validators of one committee, the second at a lower slot",
				Duties: Duties{PTCSlots: []phase0.Slot{dutySlot + 1}, SecondValidator: secondValidator(dutySlot)},
				Messages: []*ReceivedMessage{
					received(ptc(1, dutySlot+1), "peer-1", dutySlot+1, onTime),
					// The first validator's slot is no slot the signer advanced past for the second validator.
					received(ptcSecond(1, dutySlot), "peer-1", dutySlot+1, onTime),
				},
			},
			{
				Name:   "two validators of one committee, the first one's duties used up",
				Duties: Duties{PTCSlots: []phase0.Slot{dutySlot, dutySlot + 1}, SecondValidator: secondValidator(dutySlot + 2)},
				Messages: []*ReceivedMessage{
					received(ptc(1, dutySlot), "peer-1", dutySlot, onTime),
					received(ptc(1, dutySlot+1), "peer-1", dutySlot+1, onTime),
					// The first validator has sent for as many slots of the epoch as a PTC attester may. The second
					// validator's first duty is counted on its own.
					received(ptcSecond(1, dutySlot+2), "peer-1", dutySlot+2, onTime),
				},
			},
		},
	)
}
