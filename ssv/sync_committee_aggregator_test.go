package ssv_test

import (
	"testing"

	"github.com/attestantio/go-eth2-client/spec"
	"github.com/attestantio/go-eth2-client/spec/altair"
	"github.com/attestantio/go-eth2-client/spec/phase0"
	ssz "github.com/ferranbt/fastssz"
	"github.com/herumi/bls-eth-go-binary/bls"
	"github.com/stretchr/testify/require"

	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// contributionBeaconNode is the testing beacon node, and it records the selection proofs and subnets it is asked
// contributions for.
type contributionBeaconNode struct {
	*testingutils.TestingBeaconNode

	requestedProofs  []phase0.BLSSignature
	requestedSubnets []uint64
}

func (bn *contributionBeaconNode) GetSyncCommitteeContribution(slot phase0.Slot, selectionProofs []phase0.BLSSignature, subnetIDs []uint64) (ssz.Marshaler, spec.DataVersion, error) {
	bn.requestedProofs, bn.requestedSubnets = selectionProofs, subnetIDs
	return bn.TestingBeaconNode.GetSyncCommitteeContribution(slot, selectionProofs, subnetIDs)
}

// TestSyncCommitteeContributionSelectionProofs pins which contributions the runner asks for, and when: once every
// subnet of the duty has a quorum of selection proofs, one contribution per subnet, in the duty's order, each with
// the validator's selection proof for that subnet. The vectors pin the value the runner then proposes. They cannot
// tell that a message which leaves a subnet short of its quorum is no error, which the test checks too.
func TestSyncCommitteeContributionSelectionProofs(t *testing.T) {
	duty := testingutils.TestingSyncCommitteeContributionDuty
	epoch := types.BeaconTestNetwork.EstimatedEpochAtSlot(duty.Slot)

	// message is an operator's message of partial selection proofs, one per sync committee index of the duty.
	type message struct {
		operator types.OperatorID
		// order is the order of the partial signatures, as places in the duty's order. Nil is the duty's order.
		order []int
		// badPlace is the place, in the duty's order, of a partial signature made with another operator's key.
		// Zero is none.
		badPlace int
		// rejected marks a message that completes a quorum which holds an invalid partial signature.
		rejected bool
	}
	valid := func(operator types.OperatorID) message { return message{operator: operator} }

	for _, tc := range []struct {
		name string
		// keySet is the committee's, of four operators if nil.
		keySet *testingutils.TestKeySet
		// subnets holds the subnet of each of the duty's three sync committee indices.
		subnets []uint64
		// messages arrive in order. The runner asks for contributions on the last one.
		messages        []message
		expectedSubnets []uint64
	}{
		{
			name:            "a subnet per index",
			subnets:         []uint64{0, 1, 2},
			messages:        []message{valid(1), valid(2), valid(3)},
			expectedSubnets: []uint64{0, 1, 2},
		},
		{
			name:            "two indices of one subnet",
			subnets:         []uint64{0, 0, 1},
			messages:        []message{valid(1), valid(2), valid(3)},
			expectedSubnets: []uint64{0, 1},
		},
		{
			name:            "selection proofs in another order",
			subnets:         []uint64{0, 1, 2},
			messages:        []message{valid(1), valid(2), {operator: 3, order: []int{2, 0, 1}}},
			expectedSubnets: []uint64{0, 1, 2},
		},
		{
			// Operator 3's invalid partial signature costs one subnet its quorum, which operator 4 restores.
			name:    "subnet that returns to quorum alone",
			subnets: []uint64{0, 1, 2},
			messages: []message{
				valid(1), valid(2), {operator: 3, badPlace: 1, rejected: true},
				valid(4),
			},
			expectedSubnets: []uint64{0, 1, 2},
		},
		{
			// Two subnets lose their quorum. Operator 3's second message restores the first, and operator 4 the
			// second.
			name:    "subnets that return to quorum one after the other",
			subnets: []uint64{0, 1, 2},
			messages: []message{
				valid(1), {operator: 2, badPlace: 2}, {operator: 3, badPlace: 1, rejected: true},
				valid(3),
				valid(4),
			},
			expectedSubnets: []uint64{0, 1, 2},
		},
		{
			// Of seven operators, five are a quorum. Operator 6's message leaves every subnet with a quorum once
			// its invalid partial signature is dropped, and no later message would bring a subnet to quorum again.
			name:    "invalid partial signature in a subnet that keeps its quorum",
			keySet:  testingutils.Testing7SharesSet(),
			subnets: []uint64{0, 1, 2},
			messages: []message{
				valid(1), valid(2), valid(3), valid(4), {operator: 5, badPlace: 2, rejected: true},
				{operator: 6, badPlace: 1},
			},
			expectedSubnets: []uint64{0, 1, 2},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			ks := tc.keySet
			if ks == nil {
				ks = testingutils.Testing4SharesSet()
			}
			beaconNode := &contributionBeaconNode{TestingBeaconNode: testingutils.NewTestingBeaconNode()}
			beaconNode.SetSyncCommitteeSubnets(tc.subnets)
			runner, err := testingutils.ConstructBaseRunnerWithShareMapAndBeaconNode(
				types.RoleSyncCommitteeContribution,
				map[phase0.ValidatorIndex]*types.Share{
					testingutils.TestingValidatorIndex: testingutils.TestingShare(ks, testingutils.TestingValidatorIndex),
				},
				beaconNode,
			)
			require.NoError(t, err)
			require.NoError(t, runner.StartNewDuty(&duty, ks.Threshold))

			domain, err := beaconNode.DomainData(epoch, types.DomainSyncCommitteeSelectionProof)
			require.NoError(t, err)
			partialSigs := func(msg message) *types.PartialSignatureMessages {
				order := msg.order
				if order == nil {
					order = []int{0, 1, 2}
				}
				ret := &types.PartialSignatureMessages{Type: types.ContributionProofs, Slot: duty.Slot}
				for _, i := range order {
					key := ks.Shares[msg.operator]
					if i+1 == msg.badPlace {
						key = ks.Shares[msg.operator%ks.ShareCount+1]
					}
					sig, root, err := testingutils.NewTestingKeyManager().SignBeaconObject(
						&altair.SyncAggregatorSelectionData{Slot: duty.Slot, SubcommitteeIndex: tc.subnets[i]},
						domain, key.GetPublicKey().Serialize(), types.DomainSyncCommitteeSelectionProof)
					require.NoError(t, err)
					ret.Messages = append(ret.Messages, &types.PartialSignatureMessage{
						PartialSignature: sig,
						SigningRoot:      root,
						Signer:           msg.operator,
						ValidatorIndex:   testingutils.TestingValidatorIndex,
					})
				}
				return ret
			}

			for _, msg := range tc.messages {
				require.Empty(t, beaconNode.requestedSubnets)
				err := runner.ProcessPreConsensus(partialSigs(msg))
				if msg.rejected {
					require.Error(t, err)
				} else {
					require.NoError(t, err)
				}
			}

			require.Equal(t, tc.expectedSubnets, beaconNode.requestedSubnets)
			require.Len(t, beaconNode.requestedProofs, len(beaconNode.requestedSubnets))
			for i, subnet := range beaconNode.requestedSubnets {
				root, err := types.ComputeETHSigningRoot(
					&altair.SyncAggregatorSelectionData{Slot: duty.Slot, SubcommitteeIndex: subnet}, domain)
				require.NoError(t, err)
				proof := &bls.Sign{}
				require.NoError(t, proof.Deserialize(beaconNode.requestedProofs[i][:]))
				require.Truef(t, proof.VerifyByte(ks.ValidatorPK, root[:]), "the proof sent with subnet %d is not that subnet's", subnet)
			}
		})
	}
}
