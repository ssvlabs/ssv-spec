package valcheckproposer

import (
	"github.com/attestantio/go-eth2-client/spec/bellatrix"
	"github.com/attestantio/go-eth2-client/spec/phase0"

	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests/valcheck"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// GloasBidFeeRecipient covers the fee recipient of a proposed Gloas block's bid (SIP #94 §4). The builder of an
// external bid pays the address the bid names, so the value check rejects an external bid that names any address
// but the validator's fee recipient: the one its proposer preferences sign (SIP #94 §5), here the testing share's,
// testingutils.TestingFeeRecipient.
//
// What the bid pays does not matter: one that pays through the execution layer only, or pays nothing, is held to
// the same address. A self-build bid may name any address.
func GloasBidFeeRecipient() tests.SpecTest {
	duty := testingutils.TestingProposerDutyV(gloas.DataVersionGloas)
	// Another address: the validator's fee recipient but for its last byte.
	other := testingutils.TestingFeeRecipient
	other[len(other)-1] ^= 0xff

	value := func(block *gloas.BeaconBlock, payloadRoot phase0.Root) []byte {
		dataSSZ, err := (&gloas.GloasProposalData{Block: block, PayloadRoot: payloadRoot}).MarshalSSZ()
		if err != nil {
			panic(err.Error())
		}
		byts, err := (&types.ValidatorConsensusData{Duty: *duty, Version: gloas.DataVersionGloas, DataSSZ: dataSSZ}).Encode()
		if err != nil {
			panic(err.Error())
		}
		return byts
	}
	// external is a value whose external bid pays feeRecipient: bidValue through the beacon chain and
	// executionPayment through the execution layer, both in Gwei.
	external := func(feeRecipient bellatrix.ExecutionAddress, bidValue, executionPayment phase0.Gwei) []byte {
		block := gloas.TestingBeaconBlockExternalBuild(duty.Slot, feeRecipient)
		bid := block.Body.SignedExecutionPayloadBid.Message
		bid.Value, bid.ExecutionPayment = bidValue, executionPayment
		return value(block, phase0.Root{})
	}
	selfBuild := func(feeRecipient bellatrix.ExecutionAddress) []byte {
		block := gloas.TestingBeaconBlock(duty.Slot)
		block.Body.SignedExecutionPayloadBid.Message.FeeRecipient = feeRecipient
		return value(block, testingutils.TestingGloasPayloadRoot)
	}
	accepted := func(name string, input []byte) *valcheck.SpecTest {
		return &valcheck.SpecTest{
			Name:       name,
			Network:    types.BeaconTestNetwork,
			RunnerRole: types.RoleProposer,
			Input:      input,
		}
	}
	rejected := func(name string, input []byte) *valcheck.SpecTest {
		test := accepted(name, input)
		test.ExpectedErrorCode = types.ProposerBidFeeRecipientMismatchErrorCode
		return test
	}

	return valcheck.NewMultiSpecTest(
		"gloas bid fee recipient",
		testdoc.ValCheckProposerGloasBidFeeRecipientDoc,
		[]*valcheck.SpecTest{
			accepted("external bid pays the validator's fee recipient", external(testingutils.TestingFeeRecipient, 1_000_000_000, 0)),
			rejected("external bid pays another address", external(other, 1_000_000_000, 0)),
			// A fee recipient left unset is an address like any other.
			rejected("external bid pays the zero address", external(bellatrix.ExecutionAddress{}, 1_000_000_000, 0)),
			// A bid that pays through the execution layer only has a zero value.
			accepted("external bid with only an execution payment pays the validator's fee recipient", external(testingutils.TestingFeeRecipient, 0, 42)),
			rejected("external bid with only an execution payment pays another address", external(other, 0, 42)),
			rejected("external bid with no payment names another address", external(other, 0, 0)),
			accepted("self-build bid names another address", selfBuild(other)),
		},
	)
}
