package validation

import (
	"context"
	"encoding/json"
	"math"
	"sync"
	"testing"
	"time"

	"github.com/attestantio/go-eth2-client/spec/phase0"
	pubsub "github.com/libp2p/go-libp2p-pubsub"
	pubsub_pb "github.com/libp2p/go-libp2p-pubsub/pb"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/stretchr/testify/require"

	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// The tests here cover what the vectors of p2p/spectest leave out: the edges of the windows to the millisecond,
// which the vectors stay clear of, and the rules that the reference takes from the validation of the types.

const (
	testForkEpoch = phase0.Epoch(testingutils.ForkEpochGloas)
	testSlot      = phase0.Slot(testingutils.TestingDutySlotGloas)
)

// everyDuty is a view in which the validator holds every duty.
type everyDuty struct{}

func (everyDuty) Known(types.BeaconRole, phase0.Epoch) bool { return true }

func (everyDuty) Assigned(types.BeaconRole, types.ValidatorPK, phase0.Slot) bool { return true }

func newTestValidator() *MessageValidator {
	return NewMessageValidator(types.BeaconTestNetwork, testForkEpoch, everyDuty{})
}

func slotStart(slot phase0.Slot) time.Time {
	return time.Unix(types.BeaconTestNetwork.EstimatedTimeAtSlot(slot), 0)
}

func signedPartialSigs(role types.RunnerRole, operator types.OperatorID, partialSigs *types.PartialSignatureMessages) *types.SignedSSVMessage {
	data, err := partialSigs.Encode()
	if err != nil {
		panic(err.Error())
	}
	return testingutils.SignedSSVMessageWithSigner(operator, testingutils.Testing4SharesSet().OperatorKeys[operator], &types.SSVMessage{
		MsgType: types.SSVPartialSignatureMsgType,
		MsgID:   types.NewValidatorMsgID(testingutils.TestingSSVDomainType, types.ValidatorPK(testingutils.TestingValidatorPubKey), role),
		Data:    data,
	})
}

func ptcMsg(operator types.OperatorID, slot phase0.Slot) *types.SignedSSVMessage {
	return signedPartialSigs(types.RolePTCAttester, operator,
		testingutils.PreConsensusPTCMsgForSlot(testingutils.Testing4SharesSet().Shares[operator], operator, slot))
}

func preferenceMsg(operator types.OperatorID, proposalSlot phase0.Slot) *types.SignedSSVMessage {
	return signedPartialSigs(types.RoleProposerPreferences, operator,
		testingutils.PreConsensusProposerPreferencesMsgForSlot(testingutils.Testing4SharesSet().Shares[operator], operator, proposalSlot))
}

func requireVerdict(t *testing.T, want *Error, err error) {
	t.Helper()
	if want == nil {
		require.NoError(t, err)
		return
	}
	require.ErrorIs(t, err, want)
}

func requireRejectCode(t *testing.T, code int, err error) {
	t.Helper()
	var failed *Error
	require.ErrorAs(t, err, &failed)
	require.Equal(t, Reject, failed.Verdict)
	require.Equal(t, code, failed.Code)
}

func TestVerdictJSON(t *testing.T) {
	for verdict, name := range map[Verdict]string{Accept: `"ACCEPT"`, Ignore: `"IGNORE"`, Reject: `"REJECT"`} {
		encoded, err := json.Marshal(verdict)
		require.NoError(t, err)
		require.Equal(t, name, string(encoded))

		var decoded Verdict
		require.NoError(t, json.Unmarshal(encoded, &decoded))
		require.Equal(t, verdict, decoded)
	}

	_, err := json.Marshal(Verdict(3))
	require.Error(t, err)
	var decoded Verdict
	require.Error(t, json.Unmarshal([]byte(`"accept"`), &decoded))
	require.Error(t, json.Unmarshal([]byte(`0`), &decoded))
}

// TestErrorClasses pins each rule's error to its class. A reject penalizes the sending peer, so a rule may only
// reject for what the message itself shows.
func TestErrorClasses(t *testing.T) {
	rejects := []*Error{
		ErrUnexpectedConsensusMessage, ErrPartialSigWithFullData, ErrUnknownPartialSigType,
		ErrPartialSigTypeRoleMismatch, ErrTooManyPartialSigs, ErrInconsistentValidatorIndex, ErrPartialSigTypeCount,
	}
	ignores := []*Error{
		ErrFullDataTooBig, ErrValidatorRegistrationRetired, ErrSlotAlreadyAdvanced, ErrNoDuty,
		ErrPartialSigAlreadyReceived, ErrSigningRootNotNew, ErrSigningRootBudgetExceeded, ErrEarlyMessage,
		ErrLateMessage, ErrTooManyDutiesPerEpoch,
	}
	for _, e := range rejects {
		require.Equal(t, Reject, VerdictOf(e), e.Error())
	}
	for _, e := range ignores {
		require.Equal(t, Ignore, VerdictOf(e), e.Error())
	}
	require.Equal(t, Accept, VerdictOf(nil))

	// One code per rule.
	codes := map[int]struct{}{}
	for _, e := range append(rejects, ignores...) {
		require.NotContains(t, codes, e.Code, e.Error())
		codes[e.Code] = struct{}{}
	}
	require.Len(t, codes, 17)
}

// TestWindowEdges checks the two windows to the millisecond: a message is taken from ClockErrorTolerance +
// EarlyMessageMargin before its window opens, to LateMessageMargin + ClockErrorTolerance after it closes.
func TestWindowEdges(t *testing.T) {
	proposalSlot := testSlot + 32
	firstSlotOfPreviousEpoch := types.BeaconTestNetwork.FirstSlotAtEpoch(testForkEpoch)

	for _, tc := range []struct {
		name     string
		msg      func() *types.SignedSSVMessage
		opens    time.Time
		deadline time.Time
	}{
		{
			name:     "ptc attester",
			msg:      func() *types.SignedSSVMessage { return ptcMsg(1, testSlot) },
			opens:    slotStart(testSlot),
			deadline: slotStart(testSlot + 3),
		},
		{
			name:     "proposer preferences",
			msg:      func() *types.SignedSSVMessage { return preferenceMsg(1, proposalSlot) },
			opens:    slotStart(firstSlotOfPreviousEpoch),
			deadline: slotStart(proposalSlot + 2),
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			earliest := tc.opens.Add(-1050 * time.Millisecond)
			latest := tc.deadline.Add(3050 * time.Millisecond)

			requireVerdict(t, ErrEarlyMessage, newTestValidator().Validate(tc.msg(), "peer", earliest.Add(-time.Millisecond)))
			requireVerdict(t, nil, newTestValidator().Validate(tc.msg(), "peer", earliest))
			requireVerdict(t, nil, newTestValidator().Validate(tc.msg(), "peer", latest))
			requireVerdict(t, ErrLateMessage, newTestValidator().Validate(tc.msg(), "peer", latest.Add(time.Millisecond)))
		})
	}
}

// TestFarSlot checks that a slot far past any the chain reaches is early, and overflows nothing.
func TestFarSlot(t *testing.T) {
	now := slotStart(testSlot)
	for _, slot := range []phase0.Slot{math.MaxUint64, math.MaxUint64 - 31, math.MaxInt64 / 12, testSlot + 1000} {
		requireVerdict(t, ErrEarlyMessage, newTestValidator().Validate(ptcMsg(1, slot), "peer", now))
		requireVerdict(t, ErrEarlyMessage, newTestValidator().Validate(preferenceMsg(1, slot), "peer", now))
	}
}

// TestFirstEpochs checks the proposer preferences window where there is no epoch before the proposal slot's: it
// opens with the chain.
func TestFirstEpochs(t *testing.T) {
	genesis := slotStart(0)
	validator := func() *MessageValidator {
		return NewMessageValidator(types.BeaconTestNetwork, 0, everyDuty{})
	}

	requireVerdict(t, nil, validator().Validate(preferenceMsg(1, 5), "peer", genesis))
	requireVerdict(t, nil, validator().Validate(preferenceMsg(1, 32+5), "peer", genesis))
	requireVerdict(t, ErrEarlyMessage, validator().Validate(preferenceMsg(1, 64+5), "peer", genesis))
	// A time before the chain's start is in no slot's window, but for the margin.
	requireVerdict(t, nil, validator().Validate(preferenceMsg(1, 5), "peer", genesis.Add(-time.Second)))
	requireVerdict(t, ErrEarlyMessage, validator().Validate(preferenceMsg(1, 5), "peer", genesis.Add(-2*time.Second)))
}

// TestTypesValidation checks the rules that the validator takes from the types, and the two it has for every
// message: a known role and a message type that is broadcast.
func TestTypesValidation(t *testing.T) {
	now := slotStart(testSlot)
	validate := func(msg *types.SignedSSVMessage) error {
		return newTestValidator().Validate(msg, "peer", now)
	}

	requireRejectCode(t, types.NilSSVMessageErrorCode, validate(nil))

	noSigners := ptcMsg(1, testSlot)
	noSigners.OperatorIDs, noSigners.Signatures = nil, nil
	requireRejectCode(t, types.NoSignersErrorCode, validate(noSigners))

	twoSigners := ptcMsg(1, testSlot)
	twoSigners.OperatorIDs = append(twoSigners.OperatorIDs, 2)
	twoSigners.Signatures = append(twoSigners.Signatures, twoSigners.Signatures[0])
	requireRejectCode(t, types.MessageAllowsOneSignerOnlyErrorCode, validate(twoSigners))

	withFullData := ptcMsg(1, testSlot)
	withFullData.FullData = []byte{1}
	requireVerdict(t, ErrPartialSigWithFullData, validate(withFullData))

	undecodable := ptcMsg(1, testSlot)
	undecodable.SSVMessage.Data = []byte{1, 2, 3}
	requireRejectCode(t, types.UnmarshalSSZErrorCode, validate(undecodable))

	dkg := ptcMsg(1, testSlot)
	dkg.SSVMessage.MsgType = types.DKGMsgType
	requireRejectCode(t, types.MessageTypeInvalidErrorCode, validate(dkg))

	unknownType := ptcMsg(1, testSlot)
	unknownType.SSVMessage.MsgType = 3
	requireRejectCode(t, types.MessageTypeInvalidErrorCode, validate(unknownType))

	for _, role := range []types.RunnerRole{6, 9, types.RoleUnknown} {
		unknownRole := signedPartialSigs(role, 1, testingutils.PreConsensusPTCMsgForSlot(testingutils.Testing4SharesSet().Shares[1], 1, testSlot))
		requireRejectCode(t, types.SSVMessageInvalidRoleErrorCode, validate(unknownRole))
	}

	zeroSigner := testingutils.PreConsensusPTCMsgForSlot(testingutils.Testing4SharesSet().Shares[1], 1, testSlot)
	zeroSigner.Messages[0].Signer = 0
	requireRejectCode(t, types.ZeroSignerNotAllowedErrorCode, validate(signedPartialSigs(types.RolePTCAttester, 1, zeroSigner)))
}

// TestSyncCommitteeContributionPartialSigs checks the most partial signatures that a message of the sync committee
// contribution may hold (MaxSyncCommitteeContributionPartialSigs), for both of the role's types. No vector has the
// rule: a validator with every rule first checks the validator's sync committee duty, which a vector's duties do
// not carry.
func TestSyncCommitteeContributionPartialSigs(t *testing.T) {
	partialSig := testingutils.PreConsensusPTCMsgForSlot(testingutils.Testing4SharesSet().Shares[1], 1, testSlot).Messages[0]
	// contribution returns a message of the type that holds the partial signature count times. Message validation
	// does not read what a partial signature is over.
	contribution := func(msgType types.PartialSigMsgType, count int) *types.SignedSSVMessage {
		partialSigs := &types.PartialSignatureMessages{Type: msgType, Slot: testSlot}
		for i := 0; i < count; i++ {
			partialSigs.Messages = append(partialSigs.Messages, partialSig)
		}
		return signedPartialSigs(types.RoleSyncCommitteeContribution, 1, partialSigs)
	}

	for _, msgType := range []types.PartialSigMsgType{types.ContributionProofs, types.PostConsensusPartialSig} {
		validator := newTestValidator()
		requireVerdict(t, nil, validator.Validate(contribution(msgType, 13), "peer", slotStart(testSlot)))
		requireVerdict(t, ErrTooManyPartialSigs, validator.Validate(contribution(msgType, 14), "peer", slotStart(testSlot)))
	}
}

// TestNothingRecordedUnlessAccepted checks that a message that is ignored or rejected leaves no state behind.
func TestNothingRecordedUnlessAccepted(t *testing.T) {
	validator := NewMessageValidator(types.BeaconTestNetwork, testForkEpoch, everyDuty{})

	requireVerdict(t, ErrEarlyMessage, validator.Validate(ptcMsg(1, testSlot), "peer", slotStart(testSlot-5)))
	requireVerdict(t, ErrLateMessage, validator.Validate(ptcMsg(2, testSlot), "peer", slotStart(testSlot+5)))
	twoPartialSigs := testingutils.PreConsensusPTCTooManyRootsMsg(testingutils.Testing4SharesSet().Shares[3], 3)
	requireVerdict(t, ErrTooManyPartialSigs, validator.Validate(signedPartialSigs(types.RolePTCAttester, 3, twoPartialSigs), "peer", slotStart(testSlot)))
	require.Empty(t, validator.signers)

	requireVerdict(t, nil, validator.Validate(ptcMsg(1, testSlot), "peer", slotStart(testSlot)))
	require.Len(t, validator.signers, 1)
}

// TestConcurrentValidation checks that the validator may be used from several goroutines at once: of the copies
// of one message, exactly one is accepted.
func TestConcurrentValidation(t *testing.T) {
	validator := newTestValidator()
	msg := ptcMsg(1, testSlot)

	const copies = 16
	verdicts := make([]Verdict, copies)
	var wg sync.WaitGroup
	for i := 0; i < copies; i++ {
		wg.Add(1)
		go func() {
			defer wg.Done()
			verdicts[i] = VerdictOf(validator.Validate(msg, peer.ID("peer"), slotStart(testSlot)))
		}()
	}
	wg.Wait()

	accepted := 0
	for _, verdict := range verdicts {
		if verdict == Accept {
			accepted++
		} else {
			require.Equal(t, Reject, verdict)
		}
	}
	require.Equal(t, 1, accepted)
}

func TestPubsubValidator(t *testing.T) {
	// The adapter reads the node's clock, so the message is for the current slot.
	slot := types.BeaconTestNetwork.EstimatedCurrentSlot()
	validator := NewMessageValidator(types.BeaconTestNetwork, 0, everyDuty{}).PubsubValidator()
	validate := func(msg *types.SignedSSVMessage) pubsub.ValidationResult {
		encoded, err := msg.Encode()
		require.NoError(t, err)
		return validator(context.Background(), "peer", &pubsub.Message{Message: &pubsub_pb.Message{Data: encoded}})
	}

	require.Equal(t, pubsub.ValidationAccept, validate(ptcMsg(1, slot)))
	require.Equal(t, pubsub.ValidationReject, validate(ptcMsg(1, slot)))
	require.Equal(t, pubsub.ValidationIgnore, validate(ptcMsg(2, slot+100)))
	require.Equal(t, pubsub.ValidationReject,
		validator(context.Background(), "peer", &pubsub.Message{Message: &pubsub_pb.Message{Data: []byte{1}}}))
}
