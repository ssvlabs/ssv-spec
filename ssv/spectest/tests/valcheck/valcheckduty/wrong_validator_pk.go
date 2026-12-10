package valcheckduty

import (
	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests/valcheck"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// WrongValidatorPK tests duty.PubKey wrong
func WrongValidatorPK() tests.SpecTest {
	consensusDataBytsF := func(cd *types.ValidatorConsensusData) []byte {
		// Deep-copy through an SSZ round trip.
		b, err := cd.Encode()
		if err != nil {
			panic(err.Error())
		}
		cdCopy := &types.ValidatorConsensusData{}
		if err := cdCopy.Decode(b); err != nil {
			panic(err.Error())
		}
		cdCopy.Duty.PubKey = testingutils.TestingWrongValidatorPubKey

		ret, _ := cdCopy.Encode()
		return ret
	}

	expectedErrCode := types.WrongValidatorPubkeyErrorCode
	return valcheck.NewMultiSpecTest(
		"wrong validator PK",
		testdoc.ValCheckDutyWrongValidatorPKDoc,
		[]*valcheck.SpecTest{
			{
				Name:           "committee",
				Network:        types.BeaconTestNetwork,
				RunnerRole:     types.RoleCommittee,
				Input:          testingutils.TestBeaconVoteByts,
				ExpectedSource: *testingutils.TestBeaconVote.Source,
				ExpectedTarget: *testingutils.TestBeaconVote.Target,
				// No error since input doesn't contain validator public key
			},
			{
				Name:              "sync committee aggregator",
				Network:           types.BeaconTestNetwork,
				RunnerRole:        types.RoleSyncCommitteeContribution,
				Input:             consensusDataBytsF(testingutils.TestSyncCommitteeContributionConsensusData),
				ExpectedErrorCode: expectedErrCode,
			},
			{
				Name:              "aggregator",
				Network:           types.BeaconTestNetwork,
				RunnerRole:        types.RoleAggregator,
				Input:             consensusDataBytsF(testingutils.TestAggregatorConsensusData(gloas.DataVersionGloas)),
				ExpectedErrorCode: expectedErrCode,
			},
			{
				Name:              "proposer",
				Network:           types.BeaconTestNetwork,
				RunnerRole:        types.RoleProposer,
				Input:             consensusDataBytsF(testingutils.TestProposerConsensusDataV(gloas.DataVersionGloas)),
				ExpectedErrorCode: expectedErrCode,
			},
		},
	)
}
