package valcheckcontribution

import (
	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests/valcheck"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// Contributions tests the two rules of the sync committee contribution value check on the list of contributions:
// it holds at least one, and none twice. One is enough: most validators hold one sync committee index. A
// contribution is repeated when another equals it in full, selection proof included, as the two then have one
// post-consensus signing root. Two of one subcommittee that differ are not a repeat, and neither are two with one
// selection proof.
func Contributions() tests.SpecTest {
	dutySlot := testingutils.TestingSyncCommitteeContributionDuty.Slot

	repeated := contributions()
	repeated = append(repeated, contributions()[0])

	secondRepeated := contributions()
	secondRepeated = append(secondRepeated, contributions()[1])

	thirdRepeated := contributions()
	thirdRepeated = append(thirdRepeated, contributions()[2])

	sameSubcommittee := contributions()
	sameSubcommittee[2].Contribution.SubcommitteeIndex = sameSubcommittee[1].Contribution.SubcommitteeIndex

	// The second is the first, for another block root.
	sameSelectionProof := contributions()
	sameSelectionProof[1] = contributions()[0]
	sameSelectionProof[1].Contribution.BeaconBlockRoot = testingutils.TestingSyncCommitteeWrongBlockRoot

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
				Name:              "second contribution repeated",
				Network:           types.BeaconTestNetwork,
				RunnerRole:        types.RoleSyncCommitteeContribution,
				DutySlot:          dutySlot,
				Input:             valueOf(secondRepeated),
				ExpectedErrorCode: types.SyncCommitteeContributionRepeatedErrorCode,
			},
			{
				Name:              "third contribution repeated",
				Network:           types.BeaconTestNetwork,
				RunnerRole:        types.RoleSyncCommitteeContribution,
				DutySlot:          dutySlot,
				Input:             valueOf(thirdRepeated),
				ExpectedErrorCode: types.SyncCommitteeContributionRepeatedErrorCode,
			},
			{
				Name:       "one contribution",
				Network:    types.BeaconTestNetwork,
				RunnerRole: types.RoleSyncCommitteeContribution,
				DutySlot:   dutySlot,
				Input:      valueOf(contributions()[:1]),
			},
			{
				Name:       "two contributions of one subcommittee that differ",
				Network:    types.BeaconTestNetwork,
				RunnerRole: types.RoleSyncCommitteeContribution,
				DutySlot:   dutySlot,
				Input:      valueOf(sameSubcommittee),
			},
			{
				Name:       "two contributions with one selection proof that differ",
				Network:    types.BeaconTestNetwork,
				RunnerRole: types.RoleSyncCommitteeContribution,
				DutySlot:   dutySlot,
				Input:      valueOf(sameSelectionProof),
			},
		},
	)
}
