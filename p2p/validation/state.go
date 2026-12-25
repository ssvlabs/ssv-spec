package validation

import (
	"github.com/attestantio/go-eth2-client/spec/phase0"
	"github.com/libp2p/go-libp2p/core/peer"

	"github.com/ssvlabs/ssv-spec/types"
)

// signerID identifies a signer: an operator, for one validator's role.
type signerID struct {
	msgID  types.MessageID
	signer types.OperatorID
}

// signerState is what a signer's accepted partial signature messages add up to. The reference never drops any of
// it. A node may drop a slot's state once the slot's lateness limit has passed, and no sooner: a message that the
// state held back would be accepted and forwarded as new (SIP #94 §7). For the proposer preferences that keeps a
// slot's state from the start of the epoch before the slot's, so the duty counts of up to three epochs at once.
type signerState struct {
	// slots is what the signer sent for each slot.
	slots map[phase0.Slot]*slotState
	// highestSlot is the highest of those slots.
	highestSlot phase0.Slot
	// dutySlots is the slots of each epoch that the signer sent a message for.
	dutySlots map[phase0.Epoch]map[phase0.Slot]struct{}
}

// slotState is what a signer sent for one slot.
type slotState struct {
	// deliveredBy is the peer that delivered the signer's first message of each partial signature type.
	deliveredBy map[types.PartialSigMsgType]peer.ID
	// signingRoots is the distinct signing roots the signer sent, by partial signature type. They are the
	// signer's, not a peer's, so a repeat is told whichever peer delivers it.
	signingRoots map[types.PartialSigMsgType]map[[32]byte]struct{}
}

// sentFor returns what the signer sent for the slot, nil if nothing. A nil signer has sent nothing.
func (s *signerState) sentFor(slot phase0.Slot) *slotState {
	if s == nil {
		return nil
	}
	return s.slots[slot]
}

// advancedPast reports whether the signer sent a message for a slot after the given one.
func (s *signerState) advancedPast(slot phase0.Slot) bool {
	return s != nil && s.highestSlot > slot
}

// dutiesIn returns the number of slots of the epoch that the signer sent a message for.
func (s *signerState) dutiesIn(epoch phase0.Epoch) int {
	if s == nil {
		return 0
	}
	return len(s.dutySlots[epoch])
}

// record adds an accepted partial signature message, which the peer delivered, to its signer's state.
func (v *MessageValidator) record(id signerID, partialSigs *types.PartialSignatureMessages, from peer.ID) {
	signer := v.signers[id]
	if signer == nil {
		signer = &signerState{
			slots:     make(map[phase0.Slot]*slotState),
			dutySlots: make(map[phase0.Epoch]map[phase0.Slot]struct{}),
		}
		v.signers[id] = signer
	}

	slot := partialSigs.Slot
	epoch := v.network.EstimatedEpochAtSlot(slot)

	sent := signer.slots[slot]
	if sent == nil {
		sent = &slotState{
			deliveredBy:  make(map[types.PartialSigMsgType]peer.ID),
			signingRoots: make(map[types.PartialSigMsgType]map[[32]byte]struct{}),
		}
		signer.slots[slot] = sent
	}
	if _, ok := sent.deliveredBy[partialSigs.Type]; !ok {
		sent.deliveredBy[partialSigs.Type] = from
	}
	if sent.signingRoots[partialSigs.Type] == nil {
		sent.signingRoots[partialSigs.Type] = make(map[[32]byte]struct{})
	}
	for _, partialSig := range partialSigs.Messages {
		sent.signingRoots[partialSigs.Type][partialSig.SigningRoot] = struct{}{}
	}

	if slot > signer.highestSlot {
		signer.highestSlot = slot
	}
	if signer.dutySlots[epoch] == nil {
		signer.dutySlots[epoch] = make(map[phase0.Slot]struct{})
	}
	signer.dutySlots[epoch][slot] = struct{}{}
}
