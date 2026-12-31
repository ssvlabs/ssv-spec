package valcheckduty

import (
	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests/valcheck"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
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
				Input:             testingutils.TestProposerConsensusDataBytsV(gloas.DataVersionGloas),
				ExpectedSource:    *testingutils.TestBeaconVote.Source,
				ExpectedTarget:    *testingutils.TestBeaconVote.Target,
				ExpectedErrorCode: types.DecodeBeaconVoteErrorCode,
			},
			{
				// The pre-Gloas encoding of a valid vote: the same vote without its AttestationDataIndex. The two
				// encodings reject each other on length (SIP #94 §2).
				Name:              "committee pre-gloas vote",
				Network:           types.BeaconTestNetwork,
				RunnerRole:        types.RoleCommittee,
				Input:             testingutils.TestPreGloasBeaconVoteByts,
				ExpectedSource:    *testingutils.TestBeaconVote.Source,
				ExpectedTarget:    *testingutils.TestBeaconVote.Target,
				ExpectedErrorCode: types.DecodeBeaconVoteErrorCode,
			},
			{
				Name:              "proposer",
				Network:           types.BeaconTestNetwork,
				RunnerRole:        types.RoleProposer,
				Input:             testingutils.TestBeaconVoteByts,
				ExpectedErrorCode: types.ProposerConsensusDataDecodeErrorCode,
			},
			validatorCase("aggregator", types.RoleAggregator),
			validatorCase("sync committee contribution", types.RoleSyncCommitteeContribution),
		},
	)
}
