package ssv_test

import (
	"testing"

	"github.com/attestantio/go-eth2-client/spec"
	"github.com/attestantio/go-eth2-client/spec/phase0"
	ssz "github.com/ferranbt/fastssz"
	"github.com/stretchr/testify/require"

	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// otherVersionBeaconNode is the testing beacon node, except that it names another version than Gloas for the
// aggregate and the contributions it returns.
type otherVersionBeaconNode struct {
	*testingutils.TestingBeaconNode
}

func (bn *otherVersionBeaconNode) SubmitAggregateSelectionProof(slot phase0.Slot, committeeIndex phase0.CommitteeIndex, committeeLength uint64, index phase0.ValidatorIndex, slotSig []byte) (ssz.Marshaler, spec.DataVersion, error) {
	aggregateAndProof, _, err := bn.TestingBeaconNode.SubmitAggregateSelectionProof(slot, committeeIndex, committeeLength, index, slotSig)
	return aggregateAndProof, spec.DataVersionElectra, err
}

func (bn *otherVersionBeaconNode) GetSyncCommitteeContribution(slot phase0.Slot, selectionProofs []phase0.BLSSignature, subnetIDs []uint64) (ssz.Marshaler, spec.DataVersion, error) {
	contributions, _, err := bn.TestingBeaconNode.GetSyncCommitteeContribution(slot, selectionProofs, subnetIDs)
	return contributions, spec.DataVersionElectra, err
}

// TestProposedValueVersionIsGloas pins that the aggregator and the sync committee contribution runners stamp the
// value they propose with the Gloas version, whatever version their beacon node names (SIP #94 §2). The testing
// beacon node names Gloas, so no vector can tell.
func TestProposedValueVersionIsGloas(t *testing.T) {
	ks := testingutils.Testing4SharesSet()
	version := gloas.DataVersionGloas
	contributionDuty := testingutils.TestingSyncCommitteeContributionDuty

	for _, tc := range []struct {
		name string
		role types.RunnerRole
		duty *types.ValidatorDuty
		// selectionProofs returns the operator's pre-consensus message for the duty.
		selectionProofs func(operator types.OperatorID) *types.PartialSignatureMessages
	}{
		{
			name: "aggregator",
			role: types.RoleAggregator,
			duty: testingutils.TestingAggregatorDuty(version),
			selectionProofs: func(operator types.OperatorID) *types.PartialSignatureMessages {
				return testingutils.PreConsensusSelectionProofMsg(ks.Shares[operator], ks.Shares[operator], operator, operator, version)
			},
		},
		{
			name: "sync committee contribution",
			role: types.RoleSyncCommitteeContribution,
			duty: &contributionDuty,
			selectionProofs: func(operator types.OperatorID) *types.PartialSignatureMessages {
				return testingutils.PreConsensusContributionProofMsg(ks.Shares[operator], ks.Shares[operator], operator, operator)
			},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			runner, err := testingutils.ConstructBaseRunnerWithShareMapAndBeaconNode(
				tc.role,
				map[phase0.ValidatorIndex]*types.Share{
					testingutils.TestingValidatorIndex: testingutils.TestingShare(ks, testingutils.TestingValidatorIndex),
				},
				&otherVersionBeaconNode{testingutils.NewTestingBeaconNode()},
			)
			require.NoError(t, err)
			require.NoError(t, runner.StartNewDuty(tc.duty, ks.Threshold))
			for _, operator := range []types.OperatorID{1, 2, 3} {
				require.NoError(t, runner.ProcessPreConsensus(tc.selectionProofs(operator)))
			}

			// The runner leads the first round, so it has proposed its value.
			proposals := runner.GetNetwork().(*testingutils.TestingNetwork).GetFullDataFromBroadcastedMessages()
			require.Len(t, proposals, 1)
			value := &types.ValidatorConsensusData{}
			require.NoError(t, value.Decode(proposals[0]))
			require.Equal(t, gloas.DataVersionGloas, value.Version)
		})
	}
}
