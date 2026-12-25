package msgvalidation

import (
	"github.com/attestantio/go-eth2-client/spec/phase0"

	"github.com/ssvlabs/ssv-spec/p2p/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/p2p/validation"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// The role and the partial signature type of the validator registration, which Gloas retires (SIP #94 §5). The
// reference keeps the two values reserved.
const (
	roleValidatorRegistration       = types.RunnerRole(4)
	validatorRegistrationPartialSig = types.PartialSigMsgType(4)
)

// validatorRegistration returns the operator's validator registration message stamped with the slot. Message
// validation does not read what a partial signature is over, so its signing root is an arbitrary one.
func validatorRegistration(operator types.OperatorID, slot phase0.Slot) *types.SignedSSVMessage {
	partialSig := ptcPartialSigs(operator, dutySlot).Messages[0]
	return partialSigMessage(roleValidatorRegistration, operator, &types.PartialSignatureMessages{
		Type: validatorRegistrationPartialSig,
		Slot: slot,
		Messages: []*types.PartialSignatureMessage{{
			PartialSignature: partialSig.PartialSignature,
			SigningRoot:      testingutils.TestingBlockRoot,
			Signer:           operator,
			ValidatorIndex:   testingutils.TestingValidatorIndex,
		}},
	})
}

// ValidatorRegistrationFork tests the two rules that end the validator registration at the fork (SIP #94 §7). A
// registration stamped with a Gloas slot is rejected. One stamped with a slot from before, which is what an honest
// operator sends, is taken through the fork epoch and ignored after it: registrations have no lateness limit, so
// by then it can only be a replay.
func ValidatorRegistrationFork() *MultiSpecTest {
	return NewMultiSpecTest(
		"msg validation validator registration fork",
		testdoc.MsgValidationValidatorRegistrationForkDoc,
		[]*SpecTest{
			{
				Name: "gloas slot",
				Messages: []*ReceivedMessage{
					received(validatorRegistration(1, forkSlot), "peer-1", forkSlot, onTime).
						rejectedWithCode(types.SSVMessageInvalidRoleErrorCode),
				},
			},
			{
				Name: "slot before gloas, received before the fork",
				Messages: []*ReceivedMessage{
					received(validatorRegistration(1, forkSlot-1), "peer-1", forkSlot-1, onTime),
				},
			},
			{
				Name: "slot before gloas, received in the fork epoch",
				Messages: []*ReceivedMessage{
					received(validatorRegistration(1, forkSlot-1), "peer-1", forkSlot+slotsPerEpoch-1, onTime),
				},
			},
			{
				Name: "slot before gloas, received after the fork epoch",
				Messages: []*ReceivedMessage{
					received(validatorRegistration(1, forkSlot-1), "peer-1", forkSlot+slotsPerEpoch, onTime).
						ignored(validation.ErrValidatorRegistrationRetired),
				},
			},
		},
	)
}
