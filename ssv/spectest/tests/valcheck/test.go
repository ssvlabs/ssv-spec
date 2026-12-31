package valcheck

import (
	"slices"
	"testing"

	"github.com/attestantio/go-eth2-client/spec/phase0"
	"github.com/stretchr/testify/require"

	"github.com/ssvlabs/ssv-spec/qbft"
	"github.com/ssvlabs/ssv-spec/ssv"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

type SpecTest struct {
	Name           string
	Type           string
	Documentation  string
	Network        types.BeaconNetwork
	RunnerRole     types.RunnerRole
	DutySlot       phase0.Slot // Running duty slot: the RoleCommittee vote check's slot, and the running-slot bind of RoleProposer, RoleAggregator and RoleSyncCommitteeContribution (0 skips the bind, so leave it unset unless testing that bind)
	Input          []byte
	ExpectedSource phase0.Checkpoint        // Specify expected source epoch for beacon vote value check
	ExpectedTarget phase0.Checkpoint        // Specify expected target epoch for beacon vote value check
	SlashableSlots map[string][]phase0.Slot // map share pk to a list of slashable slots
	// SignedAttestations seeds each share pk's slashing-protection history with attestation data it has already
	// signed; a differing attestation data for a recorded slot is a double vote.
	SignedAttestations map[string][]*phase0.AttestationData `json:"SignedAttestations,omitempty"`
	ShareValidatorsPK  []types.ShareValidatorPK             `json:"ShareValidatorsPK,omitempty"` // Optional. Specify validators shares for beacon vote value check
	// SameSlotBlockRoots are the roots of the blocks this operator knows to have been proposed at DutySlot, for
	// the beacon vote value check's same-slot rule (SIP #94 §2). None means it has no such view.
	SameSlotBlockRoots []phase0.Root `json:"SameSlotBlockRoots,omitempty"`
	ExpectedErrorCode  int
	AnyError           bool
	PrivateKeys        *testingutils.PrivateKeyInfo `json:"PrivateKeys,omitempty"`
}

func (test *SpecTest) TestName() string {
	return test.Name
}

func (test *SpecTest) Run(t *testing.T) {
	signer := testingutils.NewTestingKeyManager()
	if len(test.SignedAttestations) > 0 {
		signer = testingutils.NewTestingKeyManagerWithSignedAttestations(test.SlashableSlots, test.SignedAttestations)
	} else if len(test.SlashableSlots) > 0 {
		signer = testingutils.NewTestingKeyManagerWithSlashableSlots(test.SlashableSlots)
	}

	check := test.valCheckF(signer)

	err := check(test.Input)

	if test.AnyError {
		require.NotNil(t, err)
		return
	}
	tests.AssertErrorCode(t, test.ExpectedErrorCode, err)
}

func (test *SpecTest) valCheckF(signer types.BeaconSigner) qbft.ProposedValueCheckF {
	pubKeyBytes := types.ValidatorPK(testingutils.TestingValidatorPubKey)

	shareValidatorsPK := test.ShareValidatorsPK
	if len(shareValidatorsPK) == 0 {
		keySet := testingutils.Testing4SharesSet()
		sharePK := keySet.Shares[1]
		sharePKBytes := sharePK.Serialize()
		shareValidatorsPK = []types.ShareValidatorPK{sharePKBytes}
	}
	switch test.RunnerRole {
	case types.RoleCommittee:
		var sameSlotBlock func(phase0.Root) bool
		if len(test.SameSlotBlockRoots) > 0 {
			sameSlotBlock = func(blockRoot phase0.Root) bool {
				return slices.Contains(test.SameSlotBlockRoots, blockRoot)
			}
		}
		return ssv.BeaconVoteValueCheckF(signer, test.DutySlot, shareValidatorsPK, test.ExpectedSource.Epoch,
			test.ExpectedTarget.Epoch, sameSlotBlock)
	case types.RoleProposer:
		// The validator's fee recipient is the testing share's, as in the runner tests. A vector does not carry it.
		return ssv.ProposerValueCheckF(signer, test.Network, pubKeyBytes, testingutils.TestingValidatorIndex,
			shareValidatorsPK[0], testingutils.TestingFeeRecipient, func() phase0.Slot { return test.DutySlot })
	case types.RoleAggregator:
		return ssv.AggregatorValueCheckF(signer, test.Network, pubKeyBytes, testingutils.TestingValidatorIndex,
			func() phase0.Slot { return test.DutySlot })
	case types.RoleSyncCommitteeContribution:
		return ssv.SyncCommitteeContributionValueCheckF(signer, test.Network, pubKeyBytes, testingutils.TestingValidatorIndex,
			func() phase0.Slot { return test.DutySlot })
	default:
		panic("unknown role")
	}
}

func (tests *SpecTest) GetPostState() (interface{}, error) {
	return nil, nil
}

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

func (mTest *MultiSpecTest) GetPostState() (interface{}, error) {
	return nil, nil
}

func NewSpecTest(
	name string,
	documentation string,
	network types.BeaconNetwork,
	role types.RunnerRole,
	dutySlot phase0.Slot,
	input []byte,
	expectedSource phase0.Checkpoint,
	expectedTarget phase0.Checkpoint,
	slashableSlots map[string][]phase0.Slot,
	shareValidatorsPK []types.ShareValidatorPK,
	expectedErrorCode int,
	anyError bool,
) *SpecTest {
	return &SpecTest{
		Name:              name,
		Type:              "Value check: validations for input of different runner roles",
		Documentation:     documentation,
		Network:           network,
		RunnerRole:        role,
		DutySlot:          dutySlot,
		Input:             input,
		ExpectedSource:    expectedSource,
		ExpectedTarget:    expectedTarget,
		SlashableSlots:    slashableSlots,
		ShareValidatorsPK: shareValidatorsPK,
		ExpectedErrorCode: expectedErrorCode,
		AnyError:          anyError,
	}
}

func NewMultiSpecTest(name, documentation string, tests []*SpecTest) *MultiSpecTest {
	return &MultiSpecTest{
		Name:          name,
		Type:          "Multi value check: multiple value check tests",
		Documentation: documentation,
		Tests:         tests,
	}
}
