package runner

import (
	"github.com/ssvlabs/ssv-spec/qbft"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// GloasAttestationIndex tests where the attestation data index comes from (SIP #94 §2): the round-1 leader
// proposes the index its own beacon node returned, and every operator signs and submits the index the committee
// decided, whatever its own beacon node returned. The decided vote carries index 0 against the beacon node
// default of 1, so the expected attestation data is written with index 0.
func GloasAttestationIndex() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()
	version := gloas.DataVersionGloas
	height := qbft.Height(testingutils.TestingDutySlotV(version))

	decidedVote := testingutils.TestBeaconVote
	decidedVote.AttestationDataIndex = 0
	decidedVoteByts, err := decidedVote.Encode()
	if err != nil {
		panic(err.Error())
	}
	indexZero := uint64(0)

	test := func(name string, beaconNode *tests.BeaconNodeBehaviour, proposed []byte) *tests.MsgProcessingSpecTest {
		return &tests.MsgProcessingSpecTest{
			Name:   name,
			Runner: testingutils.CommitteeRunner(ks),
			Duty:   testingutils.TestingAttesterDuty(version),
			Messages: append(
				testingutils.SSVDecidingMsgsForCommitteeRunner(decidedVoteByts, ks, height),
				testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgCommittee(ks, nil, testingutils.PostConsensusAttestationMsgWithIndex(ks.Shares[1], 1, 0))),
				testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgCommittee(ks, nil, testingutils.PostConsensusAttestationMsgWithIndex(ks.Shares[2], 2, 0))),
				testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgCommittee(ks, nil, testingutils.PostConsensusAttestationMsgWithIndex(ks.Shares[3], 3, 0))),
			),
			OutputMessages: []*types.PartialSignatureMessages{
				testingutils.PostConsensusAttestationMsgWithIndex(ks.Shares[1], 1, 0),
			},
			BeaconBroadcastedRoots: []string{
				testingutils.GetSSZRootNoError(testingutils.TestingAttestationResponseBeaconObjectWithIndex(ks, 0)),
			},
			QBFTProposals: [][]byte{proposed},
			BeaconNode:    beaconNode,
		}
	}

	return tests.NewMultiMsgProcessingSpecTest(
		"gloas attestation index",
		testdoc.GloasAttestationIndexDoc,
		[]*tests.MsgProcessingSpecTest{
			// This operator leads round 1 with its own beacon node's index 1; the committee decides index 0.
			test("decided index differs from own beacon node", nil, testingutils.TestBeaconVoteByts),
			// This operator's beacon node returns index 0, so its round-1 proposal carries index 0.
			test("leader proposes own beacon node index", &tests.BeaconNodeBehaviour{AttestationDataIndex: &indexZero}, decidedVoteByts),
		},
		ks,
	)
}
