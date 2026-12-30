package msgvalidation

import (
	"encoding/hex"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/attestantio/go-eth2-client/spec/phase0"
	"github.com/libp2p/go-libp2p/core/peer"
	"github.com/stretchr/testify/require"

	"github.com/ssvlabs/ssv-spec/p2p/validation"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

const specTestType = "Message validation: the verdicts for messages received in order"

// SpecTest gives a message validator that has received nothing a sequence of messages, and expects a verdict for
// each. An accepted message counts for those after it. An ignored or rejected one does not.
//
// The reference's validator (validation.MessageValidator) has the rules that Gloas adds or changes (SIP #94 §7)
// and the limit on a consensus message's full data. So that a validator with every rule gives the same verdicts,
// each message is valid but for the rule under test: it is in the testing domain, of the validator of PrivateKeys,
// of its committee or of the second validator in Duties, and signed by an operator of that committee with the
// operator's key in PrivateKeys. A message that is expected to be accepted also arrives in time, for a duty in
// Duties.
//
// No message arrives within the margins around a window (validation.EarlyMessageMargin and
// validation.LateMessageMargin). The tests are of the windows, and the reference's own tests of the margins.
type SpecTest struct {
	Name          string
	Type          string
	Documentation string
	// Network gives the slots their times.
	Network types.BeaconNetwork
	// GloasForkEpoch is the network's Gloas fork epoch.
	GloasForkEpoch phase0.Epoch
	// Duties is what the node knows of the validators' duties.
	Duties Duties
	// Messages are the messages the node receives, in order.
	Messages    []*ReceivedMessage
	PrivateKeys *testingutils.PrivateKeyInfo `json:"PrivateKeys,omitempty"`
}

// Duties is the node's view of the duties of the validators that the test's messages are of: the validator of
// PrivateKeys and, where a test has messages of two, a second validator of its committee.
type Duties struct {
	// PTCSlots are the slots at which the validator holds a PTC assignment.
	PTCSlots []phase0.Slot `json:"PTCSlots,omitempty"`
	// ProposalSlots are the slots at which the validator holds a proposer assignment.
	ProposalSlots []phase0.Slot `json:"ProposalSlots,omitempty"`
	// SyncCommitteePeriods are the sync committee periods in which the validator is in the sync committee. The
	// reference's validator does not read them: the rule that does is from before Gloas.
	SyncCommitteePeriods []uint64 `json:"SyncCommitteePeriods,omitempty"`
	// SecondValidator is the second validator, with its duties.
	SecondValidator *ValidatorDuties `json:"SecondValidator,omitempty"`
	// UnknownPTCEpochs and UnknownProposerEpochs are the epochs whose duties the node holds no fresh view of. It
	// holds one of every other epoch's.
	UnknownPTCEpochs      []phase0.Epoch `json:"UnknownPTCEpochs,omitempty"`
	UnknownProposerEpochs []phase0.Epoch `json:"UnknownProposerEpochs,omitempty"`
}

// ValidatorDuties is the node's view of the duties of the second validator.
type ValidatorDuties struct {
	// PublicKey, in hex, and Index identify the validator.
	PublicKey string
	Index     phase0.ValidatorIndex
	// PTCSlots are the slots at which it holds a PTC assignment.
	PTCSlots []phase0.Slot `json:"PTCSlots,omitempty"`
}

// ReceivedMessage is a message that the node receives, and what its validator is expected to decide.
type ReceivedMessage struct {
	Message *types.SignedSSVMessage
	// Peer names the peer that delivers the message. Messages with the same name are from the same peer.
	Peer string
	// ArrivalSlot and ArrivalMillis give the time of arrival: ArrivalMillis milliseconds after the start of
	// ArrivalSlot, or before it if negative.
	ArrivalSlot   phase0.Slot
	ArrivalMillis int64
	// ExpectedVerdict is ACCEPT, IGNORE or REJECT.
	ExpectedVerdict validation.Verdict
	// ExpectedErrorCode is the types error code of the rule the message fails, and 0 for an accepted message.
	ExpectedErrorCode int
}

func (test *SpecTest) TestName() string {
	return test.Name
}

func (test *SpecTest) Run(t *testing.T) {
	validator := validation.NewMessageValidator(test.Network, test.GloasForkEpoch, &dutyView{test.Network, test.Duties})

	for i, received := range test.Messages {
		receivedAt := time.Unix(test.Network.EstimatedTimeAtSlot(received.ArrivalSlot), 0).
			Add(time.Duration(received.ArrivalMillis) * time.Millisecond)

		err := validator.Validate(received.Message, peer.ID(received.Peer), receivedAt)

		code := 0
		var failed *validation.Error
		if errors.As(err, &failed) {
			code = failed.Code
		}
		require.Equalf(t, received.ExpectedVerdict, validation.VerdictOf(err), "message %d: %v", i, err)
		require.Equalf(t, received.ExpectedErrorCode, code, "message %d: %v", i, err)
	}
}

// dutyView serves a test's Duties to the validator.
type dutyView struct {
	network types.BeaconNetwork
	duties  Duties
}

func (d *dutyView) Known(role types.BeaconRole, epoch phase0.Epoch) bool {
	if role == types.BNRolePTCAttester {
		return !slices.Contains(d.duties.UnknownPTCEpochs, epoch)
	}
	return !slices.Contains(d.duties.UnknownProposerEpochs, epoch)
}

func (d *dutyView) Assigned(role types.BeaconRole, validator types.ValidatorPK, slot phase0.Slot) bool {
	ptcSlots, proposalSlots := d.duties.PTCSlots, d.duties.ProposalSlots
	if validator != types.ValidatorPK(testingutils.TestingValidatorPubKey) {
		second := d.duties.SecondValidator
		if second == nil || second.PublicKey != hex.EncodeToString(validator[:]) {
			return false
		}
		ptcSlots, proposalSlots = second.PTCSlots, nil
	}

	if role == types.BNRolePTCAttester {
		return slices.Contains(ptcSlots, slot)
	}
	return slices.Contains(proposalSlots, slot)
}

// MultiSpecTest groups tests, each of which starts from a validator that has received nothing.
type MultiSpecTest struct {
	Name          string
	Type          string
	Documentation string
	Tests         []*SpecTest
	PrivateKeys   *testingutils.PrivateKeyInfo `json:"PrivateKeys,omitempty"`
}

func (mTest *MultiSpecTest) TestName() string {
	return mTest.Name
}

func (mTest *MultiSpecTest) Run(t *testing.T) {
	for _, test := range mTest.Tests {
		t.Run(test.TestName(), func(t *testing.T) {
			test.Run(t)
		})
	}
}

// NewMultiSpecTest groups the tests, and gives each the testing network and fork epoch.
func NewMultiSpecTest(name, documentation string, tests []*SpecTest) *MultiSpecTest {
	for _, test := range tests {
		test.Type = specTestType
		test.Network = types.BeaconTestNetwork
		test.GloasForkEpoch = forkEpoch
	}
	return &MultiSpecTest{
		Name:          name,
		Type:          "Multi message validation: multiple message validation tests",
		Documentation: documentation,
		Tests:         tests,
		PrivateKeys:   testingutils.BuildPrivateKeyInfo(keySet()),
	}
}
