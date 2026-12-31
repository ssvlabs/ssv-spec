package ptcattester

import (
	"github.com/attestantio/go-eth2-client/spec/phase0"

	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// FalseObservation tests that an observation with payload_present or blob_data_available set to False is signed
// and submitted like any other (SIP #94 §3): only a missing block makes the operator abstain. The beacon node
// reports a block with the given flags; the operator signs that data, its peers' partials over the same data
// reach quorum, and the submitted message carries it. The expected data is written out field by field.
func FalseObservation() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()
	slot := phase0.Slot(testingutils.TestingDutySlotGloas)

	test := func(name string, beaconNode *tests.BeaconNodeBehaviour, data *gloas.PayloadAttestationData) *tests.MsgProcessingSpecTest {
		return &tests.MsgProcessingSpecTest{
			Name:   name,
			Runner: testingutils.PTCAttesterRunner(ks),
			Duty:   testingutils.TestingPTCAttesterDuty(),
			Messages: []*types.SignedSSVMessage{
				testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgPTCAttester(nil, testingutils.PreConsensusPTCMsgForData(ks.Shares[1], 1, data))),
				testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgPTCAttester(nil, testingutils.PreConsensusPTCMsgForData(ks.Shares[2], 2, data))),
				testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgPTCAttester(nil, testingutils.PreConsensusPTCMsgForData(ks.Shares[3], 3, data))),
			},
			OutputMessages: []*types.PartialSignatureMessages{
				testingutils.PreConsensusPTCMsgForData(ks.Shares[1], 1, data),
			},
			BeaconBroadcastedRoots: []string{
				testingutils.GetSSZRootNoError(testingutils.TestingSignedPayloadAttestationMessageForData(ks, data)),
			},
			BeaconNode: beaconNode,
		}
	}

	return tests.NewMultiMsgProcessingSpecTest(
		"ptc attestation false observation",
		testdoc.PTCAttesterFalseObservationDoc,
		[]*tests.MsgProcessingSpecTest{
			test("payload absent",
				&tests.BeaconNodeBehaviour{PayloadNotPresent: true, BlobDataNotAvailable: true},
				&gloas.PayloadAttestationData{
					BeaconBlockRoot:   testingutils.TestingBlockRoot,
					Slot:              slot,
					PayloadPresent:    false,
					BlobDataAvailable: false,
				}),
			test("payload present and blob data unavailable",
				&tests.BeaconNodeBehaviour{BlobDataNotAvailable: true},
				&gloas.PayloadAttestationData{
					BeaconBlockRoot:   testingutils.TestingBlockRoot,
					Slot:              slot,
					PayloadPresent:    true,
					BlobDataAvailable: false,
				}),
		},
		ks,
	)
}
