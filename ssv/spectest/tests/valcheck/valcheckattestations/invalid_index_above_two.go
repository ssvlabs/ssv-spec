package valcheckattestations

import (
	"math"

	"github.com/attestantio/go-eth2-client/spec/phase0"

	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests/valcheck"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// InvalidIndexAboveTwo tests that attestation data indices above 2 are rejected like 2 (SIP #94 §2: only 0 =
// payload absent and 1 = payload present are valid): 3, and the largest uint64.
func InvalidIndexAboveTwo() tests.SpecTest {
	test := func(name string, index uint64) *valcheck.SpecTest {
		data := testingutils.TestBeaconVote
		data.AttestationDataIndex = phase0.CommitteeIndex(index)
		input, err := data.Encode()
		if err != nil {
			panic(err.Error())
		}
		return &valcheck.SpecTest{
			Name:              name,
			Network:           types.BeaconTestNetwork,
			RunnerRole:        types.RoleCommittee,
			DutySlot:          testingutils.TestingDutySlotGloas,
			Input:             input,
			ExpectedSource:    *data.Source,
			ExpectedTarget:    *data.Target,
			ExpectedErrorCode: types.BeaconVoteInvalidIndexErrorCode,
		}
	}

	return valcheck.NewMultiSpecTest(
		"attestation value check invalid index above two",
		testdoc.ValCheckAttestationInvalidIndexAboveTwoDoc,
		[]*valcheck.SpecTest{
			test("index 3", 3),
			test("index max uint64", math.MaxUint64),
		},
	)
}
