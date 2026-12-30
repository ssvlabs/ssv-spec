package valcheckcontribution

import (
	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests/valcheck"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// Contributions tests the two rules of the sync committee contribution value check on the list of contributions:
// it holds at least one, and none twice. A contribution is repeated when another equals it in full, selection
// proof included, as the two then have one post-consensus signing root. Two of one subcommittee that differ are
// not a repeat.
func Contributions() tests.SpecTest {
	dutySlot := testingutils.TestingSyncCommitteeContributionDuty.Slot

	repeated := contributions()
	repeated = append(repeated, contributions()[0])

	sameSubcommittee := contributions()
	sameSubcommittee[2].Contribution.SubcommitteeIndex = sameSubcommittee[1].Contribution.SubcommitteeIndex

	return valcheck.NewMultiSpecTest(
		"sync committee contribution value check contributions",
		testdoc.ValCheckContributionContributionsDoc,
		[]*valcheck.SpecTest{
			{
				Name:              "no contributions",
				Network:           types.BeaconTestNetwork,
				RunnerRole:        types.RoleSyncCommitteeContribution,
				DutySlot:          dutySlot,
				Input:             valueOf(types.Contributions{}),
				ExpectedErrorCode: types.SyncCommitteeContributionsEmptyErrorCode,
			},
			{
				Name:              "repeated contribution",
				Network:           types.BeaconTestNetwork,
				RunnerRole:        types.RoleSyncCommitteeContribution,
				DutySlot:          dutySlot,
				Input:             valueOf(repeated),
				ExpectedErrorCode: types.SyncCommitteeContributionRepeatedErrorCode,
			},
			{
				Name:       "two contributions of one subcommittee that differ",
				Network:    types.BeaconTestNetwork,
				RunnerRole: types.RoleSyncCommitteeContribution,
				DutySlot:   dutySlot,
				Input:      valueOf(sameSubcommittee),
			},
		},
	)
}
