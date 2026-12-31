package committeesingleduty

import (
	"github.com/attestantio/go-eth2-client/spec/phase0"

	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests/committee"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// StartDutyInvalidOwnedDuty starts a committee duty whose duty for an owned validator is invalid: on its own, or as
// part of a committee duty
func StartDutyInvalidOwnedDuty() tests.SpecTest {

	ksMapFor1Validator := testingutils.KeySetMapForValidators(1)

	zeroPubKey := testingutils.TestingAttesterDutyForValidators(gloas.DataVersionGloas, []int{1})
	zeroPubKey.ValidatorDuties[0].PubKey = phase0.BLSPubKey{}

	// Valid on its own, but a committee runs attester and sync committee duties only
	aggregator := testingutils.TestingAttesterDutyForValidators(gloas.DataVersionGloas, []int{1})
	aggregator.ValidatorDuties[0].Type = types.BNRoleAggregator

	return committee.NewMultiCommitteeSpecTest(
		"start duty invalid owned duty",
		testdoc.CommitteeStartDutyInvalidOwnedDutyDoc,
		[]*committee.CommitteeSpecTest{
			{
				Name:              "zero pubkey",
				Committee:         testingutils.BaseCommittee(ksMapFor1Validator),
				Input:             []interface{}{zeroPubKey},
				ExpectedErrorCode: types.InvalidValidatorDutyErrorCode,
			},
			{
				Name:              "role that a committee does not run",
				Committee:         testingutils.BaseCommittee(ksMapFor1Validator),
				Input:             []interface{}{aggregator},
				ExpectedErrorCode: types.WrongBeaconRoleTypeErrorCode,
			},
		},
		nil,
	)
}
