package valcheckduty

import (
	"github.com/attestantio/go-eth2-client/spec/phase0"

	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests/valcheck"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// WrongValidatorIndex tests duty.ValidatorIndex wrong, above the validator's index and below it
func WrongValidatorIndex() tests.SpecTest {
	consensusDataBytsF := func(cd *types.ValidatorConsensusData, validatorIndex phase0.ValidatorIndex) []byte {
		// Deep-copy through an SSZ round trip.
		b, err := cd.Encode()
		if err != nil {
			panic(err.Error())
		}
		cdCopy := types.ValidatorConsensusData{}
		if err := cdCopy.Decode(b); err != nil {
			panic(err.Error())
		}
		cdCopy.Duty.ValidatorIndex = validatorIndex

		ret, _ := cdCopy.Encode()
		return ret
	}

	expectedErrCode := types.WrongValidatorIndexErrorCode
	return valcheck.NewMultiSpecTest(
		"wrong validator index",
		testdoc.ValCheckDutyWrongValidatorIndexDoc,
		[]*valcheck.SpecTest{
			{
				Name:           "committee",
				Network:        types.BeaconTestNetwork,
				RunnerRole:     types.RoleCommittee,
				Input:          testingutils.TestBeaconVoteByts,
				ExpectedSource: *testingutils.TestBeaconVote.Source,
				ExpectedTarget: *testingutils.TestBeaconVote.Target,
				// No error since input doesn't contain validator index
			},
			{
				Name:              "sync committee aggregator",
				Network:           types.BeaconTestNetwork,
				RunnerRole:        types.RoleSyncCommitteeContribution,
				Input:             consensusDataBytsF(testingutils.TestSyncCommitteeContributionConsensusData, testingutils.TestingWrongValidatorIndex),
				ExpectedErrorCode: expectedErrCode,
			},
			{
				Name:              "sync committee aggregator, index below",
				Network:           types.BeaconTestNetwork,
				RunnerRole:        types.RoleSyncCommitteeContribution,
				Input:             consensusDataBytsF(testingutils.TestSyncCommitteeContributionConsensusData, testingutils.TestingValidatorIndex-1),
				ExpectedErrorCode: expectedErrCode,
			},
			{
				Name:              "aggregator",
				Network:           types.BeaconTestNetwork,
				RunnerRole:        types.RoleAggregator,
				Input:             consensusDataBytsF(testingutils.TestAggregatorConsensusData(gloas.DataVersionGloas), testingutils.TestingWrongValidatorIndex),
				ExpectedErrorCode: expectedErrCode,
			},
			{
				Name:              "aggregator, index below",
				Network:           types.BeaconTestNetwork,
				RunnerRole:        types.RoleAggregator,
				Input:             consensusDataBytsF(testingutils.TestAggregatorConsensusData(gloas.DataVersionGloas), testingutils.TestingValidatorIndex-1),
				ExpectedErrorCode: expectedErrCode,
			},
			{
				Name:              "proposer",
				Network:           types.BeaconTestNetwork,
				RunnerRole:        types.RoleProposer,
				Input:             consensusDataBytsF(testingutils.TestProposerConsensusDataV(gloas.DataVersionGloas), testingutils.TestingWrongValidatorIndex),
				ExpectedErrorCode: expectedErrCode,
			},
			{
				Name:              "proposer, index below",
				Network:           types.BeaconTestNetwork,
				RunnerRole:        types.RoleProposer,
				Input:             consensusDataBytsF(testingutils.TestProposerConsensusDataV(gloas.DataVersionGloas), testingutils.TestingValidatorIndex-1),
				ExpectedErrorCode: expectedErrCode,
			},
		},
	)
}
