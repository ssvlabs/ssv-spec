package consensus

import (
	"crypto/rsa"

	"github.com/ssvlabs/ssv-spec/qbft"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// DecidedAggregatorValueWrongSlot tests that a decided aggregator value for a slot other than the running duty's is
// rejected by the value check's running-slot bind, so the runner never signs an aggregate and proof of a slot it
// is not aggregating for.
func DecidedAggregatorValueWrongSlot() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()
	version := gloas.DataVersionGloas
	duty := testingutils.TestingAggregatorDuty(version)
	wrongSlot := duty.Slot + 1

	// A value that is valid on its own terms but for the next slot: its duty and its aggregate are of that slot.
	wrongDuty := testingutils.TestingAggregatorDuty(version)
	wrongDuty.Slot = wrongSlot
	aggregateAndProof := testingutils.TestingGloasAggregateAndProofV(testingutils.TestingValidatorIndex, version)
	aggregateAndProof.Aggregate.Data.Slot = wrongSlot
	dataSSZ, err := aggregateAndProof.MarshalSSZ()
	if err != nil {
		panic(err.Error())
	}
	wrongValue, err := (&types.ValidatorConsensusData{Duty: *wrongDuty, Version: version, DataSSZ: dataSSZ}).Encode()
	if err != nil {
		panic(err.Error())
	}

	return &tests.MsgProcessingSpecTest{
		Name:          "consensus decided aggregator value for wrong slot",
		Documentation: testdoc.ConsensusDecidedAggregatorValueWrongSlotDoc,
		Runner:        testingutils.AggregatorRunner(ks),
		Duty:          duty,
		Messages: []*types.SignedSSVMessage{
			testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgAggregator(nil, testingutils.PreConsensusSelectionProofMsg(ks.Shares[1], ks.Shares[1], 1, 1, version))),
			testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgAggregator(nil, testingutils.PreConsensusSelectionProofMsg(ks.Shares[2], ks.Shares[2], 2, 2, version))),
			testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgAggregator(nil, testingutils.PreConsensusSelectionProofMsg(ks.Shares[3], ks.Shares[3], 3, 3, version))),
			testingutils.TestingCommitMultiSignerMessageWithHeightIdentifierAndFullData(
				[]*rsa.PrivateKey{ks.OperatorKeys[1], ks.OperatorKeys[2], ks.OperatorKeys[3]},
				[]types.OperatorID{1, 2, 3},
				qbft.Height(duty.Slot),
				testingutils.AggregatorMsgID,
				wrongValue,
			),
		},
		OutputMessages: []*types.PartialSignatureMessages{
			testingutils.PreConsensusSelectionProofMsg(ks.Shares[1], ks.Shares[1], 1, 1, version),
		},
		ExpectedErrorCode: types.AggregatorDutySlotMismatchErrorCode,
	}
}
