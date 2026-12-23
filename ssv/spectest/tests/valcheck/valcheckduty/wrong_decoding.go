package valcheckduty

import (
	"github.com/attestantio/go-eth2-client/spec"

	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests/valcheck"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// WrongDecoding tests that each role's value check rejects a value that does not decode for it
func WrongDecoding() tests.SpecTest {
	validatorCase := func(name string, role types.RunnerRole) *valcheck.SpecTest {
		return &valcheck.SpecTest{
			Name:       name,
			Network:    types.BeaconTestNetwork,
			RunnerRole: role,
			Input:      testingutils.TestBeaconVoteByts,
			AnyError:   true,
		}
	}

	return valcheck.NewMultiSpecTest(
		"wrong decoding",
		testdoc.ValCheckBadDecodingDoc,
		[]*valcheck.SpecTest{
			{
				Name:              "committee",
				Network:           types.BeaconTestNetwork,
				RunnerRole:        types.RoleCommittee,
				Input:             testingutils.TestProposerConsensusDataBytsV(spec.DataVersionDeneb),
				ExpectedSource:    *testingutils.TestBeaconVote.Source,
				ExpectedTarget:    *testingutils.TestBeaconVote.Target,
				ExpectedErrorCode: types.DecodeBeaconVoteErrorCode,
			},
			validatorCase("proposer", types.RoleProposer),
			validatorCase("aggregator", types.RoleAggregator),
			validatorCase("sync committee contribution", types.RoleSyncCommitteeContribution),
		},
	)
}
