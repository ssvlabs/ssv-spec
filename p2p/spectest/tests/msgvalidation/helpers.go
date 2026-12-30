package msgvalidation

import (
	"encoding/hex"
	"fmt"

	"github.com/attestantio/go-eth2-client/spec/phase0"

	"github.com/ssvlabs/ssv-spec/p2p/validation"
	"github.com/ssvlabs/ssv-spec/qbft"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

const (
	slotsPerEpoch = 32
	// slotMillis is the length of a slot.
	slotMillis = 12000

	// forkEpoch is the tests' Gloas fork epoch, and forkSlot its first slot.
	forkEpoch = phase0.Epoch(testingutils.ForkEpochGloas)
	forkSlot  = phase0.Slot(forkEpoch * slotsPerEpoch)
	// dutySlot is the slot of most of the tests' duties, in the fork epoch.
	dutySlot = phase0.Slot(testingutils.TestingDutySlotGloas)
	// syncCommitteePeriod is dutySlot's sync committee period, of EPOCHS_PER_SYNC_COMMITTEE_PERIOD (256) epochs.
	syncCommitteePeriod = uint64(forkEpoch / 256)

	// secondValidatorIndex is the index of the tests' second validator, which the testing committee also serves.
	secondValidatorIndex = phase0.ValidatorIndex(2)

	// onTime is a time of arrival, in milliseconds into a slot, within every role's window for the slot.
	onTime = 9000
	// offEdge is how far, in milliseconds, the tests stay from a window's edges: past message validation's margins
	// (validation.EarlyMessageMargin and validation.LateMessageMargin).
	offEdge = 6000
)

func keySet() *testingutils.TestKeySet {
	return testingutils.Testing4SharesSet()
}

// secondKeySet returns the second validator's keys. Its operators' keys are those of keySet.
func secondKeySet() *testingutils.TestKeySet {
	return testingutils.TestingKeySetMap[secondValidatorIndex]
}

// secondValidator returns the second validator, with PTC assignments at the slots.
func secondValidator(ptcSlots ...phase0.Slot) *ValidatorDuties {
	return &ValidatorDuties{
		PublicKey: hex.EncodeToString(secondKeySet().ValidatorPK.Serialize()),
		Index:     secondValidatorIndex,
		PTCSlots:  ptcSlots,
	}
}

// partialSigMessage returns the operator's message of the partial signatures, for the testing validator's role.
func partialSigMessage(role types.RunnerRole, operator types.OperatorID, partialSigs *types.PartialSignatureMessages) *types.SignedSSVMessage {
	return partialSigMessageOf(types.ValidatorPK(testingutils.TestingValidatorPubKey), role, operator, partialSigs)
}

// partialSigMessageOf returns the operator's message of the partial signatures, for the validator's role.
func partialSigMessageOf(validator types.ValidatorPK, role types.RunnerRole, operator types.OperatorID, partialSigs *types.PartialSignatureMessages) *types.SignedSSVMessage {
	data, err := partialSigs.Encode()
	if err != nil {
		panic(err.Error())
	}
	return testingutils.SignedSSVMessageWithSigner(operator, keySet().OperatorKeys[operator], &types.SSVMessage{
		MsgType: types.SSVPartialSignatureMsgType,
		MsgID:   types.NewValidatorMsgID(testingutils.TestingSSVDomainType, validator, role),
		Data:    data,
	})
}

// ptcPartialSigs returns the operator's PTC partial signature for the slot.
func ptcPartialSigs(operator types.OperatorID, slot phase0.Slot) *types.PartialSignatureMessages {
	return testingutils.PreConsensusPTCMsgForSlot(keySet().Shares[operator], operator, slot)
}

// ptc returns the operator's PTC message for the slot.
func ptc(operator types.OperatorID, slot phase0.Slot) *types.SignedSSVMessage {
	return partialSigMessage(types.RolePTCAttester, operator, ptcPartialSigs(operator, slot))
}

// ptcSecond returns the operator's PTC message for the slot, of the second validator.
func ptcSecond(operator types.OperatorID, slot phase0.Slot) *types.SignedSSVMessage {
	partialSigs := testingutils.PreConsensusPTCMsgForSlot(secondKeySet().Shares[operator], operator, slot)
	for _, partialSig := range partialSigs.Messages {
		partialSig.ValidatorIndex = secondValidatorIndex
	}
	return partialSigMessageOf(types.ValidatorPK(secondKeySet().ValidatorPK.Serialize()), types.RolePTCAttester, operator, partialSigs)
}

// ptcOther returns another PTC message of the operator for the slot: over another observation, so with another
// signing root.
func ptcOther(operator types.OperatorID, slot phase0.Slot) *types.SignedSSVMessage {
	return partialSigMessage(types.RolePTCAttester, operator, testingutils.PreConsensusPTCMsgForData(
		keySet().Shares[operator], operator, testingutils.TestingDivergingPayloadAttestationData(slot)))
}

// preferencePartialSigs returns the operator's partial signature over the proposal slot's preferences. Each
// version has its own target gas limit, so its own signing root.
func preferencePartialSigs(operator types.OperatorID, proposalSlot phase0.Slot, version int) *types.PartialSignatureMessages {
	return testingutils.PreConsensusProposerPreferencesGasLimitMsg(keySet().Shares[operator], operator, proposalSlot,
		uint64(types.DefaultGasLimit+version)) // #nosec G115 -- a small test number
}

// preference returns the operator's proposer preferences message for the proposal slot.
func preference(operator types.OperatorID, proposalSlot phase0.Slot, version int) *types.SignedSSVMessage {
	return partialSigMessage(types.RoleProposerPreferences, operator, preferencePartialSigs(operator, proposalSlot, version))
}

// requestAuthPartialSigs returns the operator's partial signatures over the proposal slot's builder request
// auths, one per builder given, in that order. Each builder's auth has its own signing root.
func requestAuthPartialSigs(operator types.OperatorID, proposalSlot phase0.Slot, builders ...int) *types.PartialSignatureMessages {
	dataList := make([][]byte, 0, len(builders))
	for _, builder := range builders {
		dataList = append(dataList, []byte(fmt.Sprintf("builder-%d.example", builder)))
	}
	return testingutils.PreConsensusBuilderRequestAuthMsgForSlot(keySet().Shares[operator], operator, dataList, proposalSlot)
}

// requestAuth returns the operator's builder request auth message for the proposal slot.
func requestAuth(operator types.OperatorID, proposalSlot phase0.Slot, builders ...int) *types.SignedSSVMessage {
	return partialSigMessage(types.RoleProposerPreferences, operator, requestAuthPartialSigs(operator, proposalSlot, builders...))
}

// received returns a message that the peer delivers millis milliseconds into the slot, and that is expected to be
// accepted.
func received(msg *types.SignedSSVMessage, peer string, slot phase0.Slot, millis int64) *ReceivedMessage {
	return &ReceivedMessage{
		Message:         msg,
		Peer:            peer,
		ArrivalSlot:     slot,
		ArrivalMillis:   millis,
		ExpectedVerdict: validation.Accept,
	}
}

// ignored expects the message to be ignored, by the rule of the error.
func (m *ReceivedMessage) ignored(err *validation.Error) *ReceivedMessage {
	if err.Verdict != validation.Ignore {
		panic(fmt.Sprintf("not an ignore: %v", err))
	}
	m.ExpectedVerdict, m.ExpectedErrorCode = validation.Ignore, err.Code
	return m
}

// rejected expects the message to be rejected, by the rule of the error.
func (m *ReceivedMessage) rejected(err *validation.Error) *ReceivedMessage {
	if err.Verdict != validation.Reject {
		panic(fmt.Sprintf("not a reject: %v", err))
	}
	m.ExpectedVerdict, m.ExpectedErrorCode = validation.Reject, err.Code
	return m
}

// rejectedWithCode expects the message to be rejected by its own types' validation, under that validation's
// error code.
func (m *ReceivedMessage) rejectedWithCode(code int) *ReceivedMessage {
	m.ExpectedVerdict, m.ExpectedErrorCode = validation.Reject, code
	return m
}

// consensusMessage returns the operator's first-round proposal of the full data, for the slot's duty of the
// testing validator's role. The committee role gets the testing committee's message ID.
func consensusMessage(role types.RunnerRole, operator types.OperatorID, slot phase0.Slot, fullData []byte) *types.SignedSSVMessage {
	msgID := types.NewValidatorMsgID(testingutils.TestingSSVDomainType, types.ValidatorPK(testingutils.TestingValidatorPubKey), role)
	if role == types.RoleCommittee {
		msgID = testingutils.CommitteeMsgIDForKeySet(keySet())
	}
	return testingutils.TestingProposalMessageWithIdentifierAndFullData(
		keySet().OperatorKeys[operator], operator, msgID[:], fullData, qbft.Height(slot))
}

// leader returns the operator that leads the first round for the slot's duty, in the testing committee of four.
func leader(slot phase0.Slot) types.OperatorID {
	return types.OperatorID(uint64(slot)%4 + 1)
}
