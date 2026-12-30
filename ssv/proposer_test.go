package ssv_test

import (
	"testing"

	"github.com/attestantio/go-eth2-client/spec/phase0"
	"github.com/stretchr/testify/require"

	"github.com/ssvlabs/ssv-spec/qbft"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// TestProposerPostConsensusRootsFollowDecidedValue pins that the proposer derives its post-consensus roots again
// for each duty's decided value. What it caches between packets is not part of the runner's JSON, and a vector
// runs a single duty on a runner that starts without it, so no vector can cover a second duty.
func TestProposerPostConsensusRootsFollowDecidedValue(t *testing.T) {
	ks := testingutils.Testing4SharesSet()
	runner := testingutils.ProposerRunner(ks)
	validator := testingutils.BaseValidator(ks)
	validator.DutyRunners[types.RoleProposer] = runner
	validator.Network = runner.GetNetwork()

	quorum := []types.OperatorID{1, 2, 3}
	var expectedRoots []string
	for _, slot := range []phase0.Slot{testingutils.TestingDutySlotGloas, testingutils.TestingDutySlotGloasNextEpoch} {
		duty := testingutils.TestingProposerDutyForSlot(slot)
		proposal := testingutils.TestingGloasProposalData(slot)
		consensusData := &types.ValidatorConsensusData{
			Duty:    *duty,
			Version: gloas.DataVersionGloas,
			DataSSZ: testingutils.TestingGloasProposalDataBytes(slot),
		}

		var msgs []*types.SignedSSVMessage
		for _, opID := range quorum {
			msgs = append(msgs, testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgProposer(nil, testingutils.PreConsensusRandaoMsgForSlot(ks.Shares[opID], opID, slot))))
		}
		msgs = append(msgs, testingutils.SSVDecidingMsgsForHeight(consensusData, testingutils.ProposerMsgID, qbft.Height(slot), ks)...)
		for _, opID := range quorum {
			msgs = append(msgs, testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgProposer(nil, testingutils.PostConsensusProposerMsgFor(ks.Shares[opID], opID, proposal))))
		}

		require.NoError(t, validator.StartDuty(duty))
		for _, msg := range msgs {
			require.NoError(t, validator.ProcessMessage(msg))
		}
		require.False(t, runner.HasRunningDuty())

		expectedRoots = append(expectedRoots,
			testingutils.GetSSZRootNoError(testingutils.TestingSignedBeaconBlockOf(ks, proposal)),
			testingutils.TestingSignedEnvelopeRootOf(ks, proposal),
		)
	}

	// Each duty submitted its own block and published its own reveal.
	beaconNode := runner.GetBeaconNode().(*testingutils.TestingBeaconNode)
	testingutils.CompareBroadcastedBeaconMsgsInOrder(t, expectedRoots, beaconNode.BroadcastedRoots)
}

// TestProposerEnvelopeWaitsForBlockOfItsOwnDuty pins that a duty holds its envelope until its own block submit was
// attempted (SIP #94 §6), and not the previous duty's. The second duty's envelope reaches quorum on operator 3's
// packet, whose block share is bad, and is published only once operator 4's packet completes the block. As above,
// no vector can cover a second duty.
func TestProposerEnvelopeWaitsForBlockOfItsOwnDuty(t *testing.T) {
	ks := testingutils.Testing4SharesSet()
	runner := testingutils.ProposerRunner(ks)
	validator := testingutils.BaseValidator(ks)
	validator.DutyRunners[types.RoleProposer] = runner
	validator.Network = runner.GetNetwork()
	beaconNode := runner.GetBeaconNode().(*testingutils.TestingBeaconNode)

	// decide starts the slot's duty and takes it to its decided proposal.
	decide := func(slot phase0.Slot) *gloas.GloasProposalData {
		duty := testingutils.TestingProposerDutyForSlot(slot)
		consensusData := &types.ValidatorConsensusData{
			Duty:    *duty,
			Version: gloas.DataVersionGloas,
			DataSSZ: testingutils.TestingGloasProposalDataBytes(slot),
		}

		require.NoError(t, validator.StartDuty(duty))
		for _, opID := range []types.OperatorID{1, 2, 3} {
			require.NoError(t, validator.ProcessMessage(testingutils.SignPartialSigSSVMessage(ks,
				testingutils.SSVMsgProposer(nil, testingutils.PreConsensusRandaoMsgForSlot(ks.Shares[opID], opID, slot)))))
		}
		for _, msg := range testingutils.SSVDecidingMsgsForHeight(consensusData, testingutils.ProposerMsgID, qbft.Height(slot), ks) {
			require.NoError(t, validator.ProcessMessage(msg))
		}
		return testingutils.TestingGloasProposalData(slot)
	}
	// process gives the runner the operator's post-consensus packet.
	process := func(packet *types.PartialSignatureMessages) error {
		return validator.ProcessMessage(testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgProposer(nil, packet)))
	}
	packetOf := func(opID types.OperatorID, proposal *gloas.GloasProposalData) *types.PartialSignatureMessages {
		return testingutils.PostConsensusProposerMsgFor(ks.Shares[opID], opID, proposal)
	}

	// The first duty submits its block and publishes its reveal.
	first := decide(testingutils.TestingDutySlotGloas)
	for _, opID := range []types.OperatorID{1, 2, 3} {
		require.NoError(t, process(packetOf(opID, first)))
	}
	expectedRoots := []string{
		testingutils.GetSSZRootNoError(testingutils.TestingSignedBeaconBlockOf(ks, first)),
		testingutils.TestingSignedEnvelopeRootOf(ks, first),
	}
	testingutils.CompareBroadcastedBeaconMsgsInOrder(t, expectedRoots, beaconNode.BroadcastedRoots)

	second := decide(testingutils.TestingDutySlotGloasNextEpoch)
	require.NoError(t, process(packetOf(1, second)))
	require.NoError(t, process(packetOf(2, second)))
	// Operator 3 sends its own envelope share, and as its block share one made with operator 4's key: the envelope
	// reaches quorum and the block does not reconstruct.
	badBlockShare := packetOf(3, second)
	badBlockShare.Messages[0] = testingutils.PostConsensusProposerMsgFor(ks.Shares[4], 3, second).Messages[0]
	require.Error(t, process(badBlockShare))
	// Nothing of the second duty is out yet: its envelope waits for its block.
	testingutils.CompareBroadcastedBeaconMsgsInOrder(t, expectedRoots, beaconNode.BroadcastedRoots)

	require.NoError(t, process(packetOf(4, second)))
	expectedRoots = append(expectedRoots,
		testingutils.GetSSZRootNoError(testingutils.TestingSignedBeaconBlockOf(ks, second)),
		testingutils.TestingSignedEnvelopeRootOf(ks, second),
	)
	testingutils.CompareBroadcastedBeaconMsgsInOrder(t, expectedRoots, beaconNode.BroadcastedRoots)
	require.False(t, runner.HasRunningDuty())
}
