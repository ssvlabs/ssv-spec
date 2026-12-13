package postconsensus

import (
	"github.com/ssvlabs/ssv-spec/ssv/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/ssv/spectest/tests"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// GloasPacketRootDrop tests that a Gloas (ePBS) proposer drops a whole post-consensus packet whose entries do not
// match the decided value's roots one to one (SIP #94 §4), even when it carries a valid block share. Operators 1
// and 2 send valid block-only packets; operator 3's packet carries its valid block share next to either an
// unexpected root (in both orders) or a second copy of the block root, and is rejected. Operator 4's valid
// packet then brings the block to quorum and it is broadcast. Quorum is acted on only when first crossed, so had
// operator 3's block share been kept, the block would have crossed quorum on operator 3's rejected packet and
// operator 4's packet would broadcast nothing. The positive control, block-only packets reaching quorum, is
// GloasBlockOnlyQuorum.
func GloasPacketRootDrop() tests.SpecTest {
	ks := testingutils.Testing4SharesSet()
	version := gloas.DataVersionGloas

	test := func(name string, op3Packet *types.PartialSignatureMessages, errCode int) *tests.MsgProcessingSpecTest {
		return &tests.MsgProcessingSpecTest{
			Name: name,
			Runner: decideRunner(
				testingutils.ProposerRunner(ks),
				testingutils.TestingProposerDutyV(version),
				testingutils.TestProposerConsensusDataV(version),
			),
			Duty: testingutils.TestingProposerDutyV(version),
			Messages: []*types.SignedSSVMessage{
				testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgProposer(nil, testingutils.PostConsensusProposerBlockOnlyMsgV(ks.Shares[1], 1, version))),
				testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgProposer(nil, testingutils.PostConsensusProposerBlockOnlyMsgV(ks.Shares[2], 2, version))),
				testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgProposer(nil, op3Packet)),
				testingutils.SignPartialSigSSVMessage(ks, testingutils.SSVMsgProposer(nil, testingutils.PostConsensusProposerBlockOnlyMsgV(ks.Shares[4], 4, version))),
			},
			BeaconBroadcastedRoots: []string{
				testingutils.GetSSZRootNoError(testingutils.TestingSignedBeaconBlockV(ks, version)),
			},
			DontStartDuty:     true,
			ExpectedErrorCode: errCode,
		}
	}

	return tests.NewMultiMsgProcessingSpecTest(
		"post consensus gloas packet root drop",
		testdoc.PostConsensusGloasPacketRootDropDoc,
		[]*tests.MsgProcessingSpecTest{
			test("valid block share then unexpected root",
				testingutils.PostConsensusProposerBlockPlusUnexpectedRootMsgV(ks.Shares[3], 3, version, false),
				types.WrongSigningRootErrorCode),
			test("unexpected root then valid block share",
				testingutils.PostConsensusProposerBlockPlusUnexpectedRootMsgV(ks.Shares[3], 3, version, true),
				types.WrongSigningRootErrorCode),
			test("block root twice",
				testingutils.PostConsensusProposerBlockTwiceMsgV(ks.Shares[3], 3, version),
				types.WrongRootsCountErrorCode),
		},
		ks,
	)
}
