package consensus

import (
	"crypto/rsa"

	"github.com/attestantio/go-eth2-client/spec/phase0"

	"github.com/ssvlabs/ssv-spec/qbft"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// AggregatorAggregateAndProofMismatch tests that the aggregator runner rejects a value whose aggregate and proof is
// not the duty's on each path that runs the value check: QBFT on a proposal, and the runner on a decided value.
// Each value is for the running duty and breaks one rule only: its aggregate and proof names another aggregator
// (SIP #94 §2), or has an attestation of another slot.
// valcheckaggregator.AggregatorIndex and valcheckaggregator.Slots test the value check on its own; ValidMessage and
// ValidDecided are the positive controls of the two paths.
func AggregatorAggregateAndProofMismatch() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()
	version := gloas.DataVersionGloas
	duty := testingutils.TestingAggregatorDuty(version)
	height := qbft.Height(duty.Slot)

	// valueOf returns the running duty's value with an aggregate and proof that names aggregatorIndex and whose
	// attestation is of aggregateSlot.
	valueOf := func(aggregatorIndex phase0.ValidatorIndex, aggregateSlot phase0.Slot) []byte {
		aggregateAndProof := testingutils.TestingGloasAggregateAndProofV(aggregatorIndex, version)
		aggregateAndProof.Aggregate.Data.Slot = aggregateSlot
		dataSSZ, err := aggregateAndProof.MarshalSSZ()
		if err != nil {
			panic(err.Error())
		}
		byts, err := (&types.ValidatorConsensusData{Duty: *duty, Version: version, DataSSZ: dataSSZ}).Encode()
		if err != nil {
			panic(err.Error())
		}
		return byts
	}
	wrongAggregatorValue := valueOf(duty.ValidatorIndex+1, duty.Slot)
	wrongSlotValue := valueOf(duty.ValidatorIndex, duty.Slot+1)

	// Operator 1 is the testing runners' leader.
	proposal := func(value []byte) *types.SignedSSVMessage {
		return testingutils.TestingProposalMessageWithIdentifierAndFullData(
			ks.OperatorKeys[1], types.OperatorID(1), testingutils.AggregatorMsgID, value, height)
	}
	decided := func(value []byte) *types.SignedSSVMessage {
		return testingutils.TestingCommitMultiSignerMessageWithHeightIdentifierAndFullData(
			[]*rsa.PrivateKey{ks.OperatorKeys[1], ks.OperatorKeys[2], ks.OperatorKeys[3]},
			[]types.OperatorID{1, 2, 3},
			height,
			testingutils.AggregatorMsgID,
			value,
		)
	}

	test := func(name string, consensusMsg *types.SignedSSVMessage, errCode int) *tests.MsgProcessingSpecTest {
		return &tests.MsgProcessingSpecTest{
			Name:   name,
			Runner: testingutils.AggregatorRunner(ks),
			Duty:   duty,
			Messages: []*types.SignedSSVMessage{
				testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgAggregator(nil, testingutils.PreConsensusSelectionProofMsg(ks.Shares[1], ks.Shares[1], 1, 1, version))),
				testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgAggregator(nil, testingutils.PreConsensusSelectionProofMsg(ks.Shares[2], ks.Shares[2], 2, 2, version))),
				testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgAggregator(nil, testingutils.PreConsensusSelectionProofMsg(ks.Shares[3], ks.Shares[3], 3, 3, version))),
				consensusMsg,
			},
			// The runner's own selection proof share only: it signs no aggregate and proof.
			OutputMessages: []*types.PartialSignatureMessages{
				testingutils.PreConsensusSelectionProofMsg(ks.Shares[1], ks.Shares[1], 1, 1, version),
			},
			ExpectedErrorCode: errCode,
		}
	}

	return tests.NewMultiMsgProcessingSpecTest(
		"consensus aggregator aggregate and proof mismatch",
		testdoc.ConsensusAggregatorAggregateAndProofMismatchDoc,
		[]*tests.MsgProcessingSpecTest{
			test("aggregator index does not match duty validator index (proposal)",
				proposal(wrongAggregatorValue), types.AggregatorIndexMismatchErrorCode),
			test("aggregator index does not match duty validator index (decided)",
				decided(wrongAggregatorValue), types.AggregatorIndexMismatchErrorCode),
			test("aggregate slot does not match duty slot (proposal)",
				proposal(wrongSlotValue), types.AggregatorAggregateSlotMismatchErrorCode),
			test("aggregate slot does not match duty slot (decided)",
				decided(wrongSlotValue), types.AggregatorAggregateSlotMismatchErrorCode),
		},
		ks,
	)
}
