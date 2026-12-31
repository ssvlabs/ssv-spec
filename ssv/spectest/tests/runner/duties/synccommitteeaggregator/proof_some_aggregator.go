package synccommitteeaggregator

import (
	"encoding/hex"

	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// SomeAggregatorQuorum tests a quorum of selection proofs of which some are aggregator
func SomeAggregatorQuorum() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()
	test := NewSyncCommitteeAggregatorProofSpecTest(
		"sync committee aggregator some are aggregators",
		testdoc.SyncCommitteeAggregatorProofSomeAggregatorDoc,
		[]*types.SignedSSVMessage{
			testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgSyncCommitteeContribution(nil, testingutils.PreConsensusContributionProofMsg(ks.Shares[1], ks.Shares[1], 1, 1))),
			testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgSyncCommitteeContribution(nil, testingutils.PreConsensusContributionProofMsg(ks.Shares[2], ks.Shares[2], 2, 2))),
			testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgSyncCommitteeContribution(nil, testingutils.PreConsensusContributionProofMsg(ks.Shares[3], ks.Shares[3], 3, 3))),
		},
		"b11cb2d6684fd612da4b885cd52080cd2d5a2c79f5a42297623205603f1f6599",
		"",
		map[string]bool{
			hex.EncodeToString(testingutils.TestingContributionProofsSigned[0][:]): true,
			hex.EncodeToString(testingutils.TestingContributionProofsSigned[1][:]): false,
			hex.EncodeToString(testingutils.TestingContributionProofsSigned[2][:]): true,
		},
		"",
		ks,
	)

	// Proofs 0 and 2 are aggregators, so the value holds their two contributions and leaves out proof 1's.
	aggregators := types.Contributions{testingutils.TestingContributionsData[0], testingutils.TestingContributionsData[2]}
	dataSSZ, err := aggregators.MarshalSSZ()
	if err != nil {
		panic(err.Error())
	}
	test.ExpectedStartValue, err = (&types.ValidatorConsensusData{
		Duty:    testingutils.TestingSyncCommitteeContributionDuty,
		Version: gloas.DataVersionGloas,
		DataSSZ: dataSSZ,
	}).Encode()
	if err != nil {
		panic(err.Error())
	}

	return test
}
