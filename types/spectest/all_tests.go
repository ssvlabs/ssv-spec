package spectest

import (
	"testing"

	"github.com/ssvlabs/ssv-spec/types/spectest/tests/blindedexecutionpayloadenvelope"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/signedbeaconblock"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/signedexecutionpayloadbid"

	"github.com/ssvlabs/ssv-spec/types/spectest/tests/beacon"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/beaconvote"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/builderrequestauth"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/committeemember"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/duty"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/encryption"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/maxmsgsize"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/operator"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/partialsigmessage"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/payloadattestationdata"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/payloadattestationmessage"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/proposerpreferences"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/share"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/signedbuilderrequestauth"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/signedproposerpreferences"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/signedssvmsg"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/ssvmsg"
	"github.com/ssvlabs/ssv-spec/types/spectest/tests/validatorconsensusdata"
	consensusdataproposer "github.com/ssvlabs/ssv-spec/types/spectest/tests/validatorconsensusdata/proposer"
)

type SpecTest interface {
	TestName() string
	Run(t *testing.T)
}

var AllTests = []SpecTest{
	ssvmsg.Encoding(),
	ssvmsg.MsgIDBelongs(),
	ssvmsg.MsgIDDoesntBelongs(),

	partialsigmessage.Encoding(),
	partialsigmessage.InvalidMsg(),
	partialsigmessage.MessageSigner0(),
	partialsigmessage.NoMsgs(),
	partialsigmessage.SigValid(),
	partialsigmessage.PartialSigValid(),
	partialsigmessage.PartialRootValid(),
	partialsigmessage.ValidContributionProofMetaData(),
	partialsigmessage.InconsistentSignedMessage(),

	share.Encoding(),
	share.Valid(),
	share.ZeroValidatorPubKey(),
	share.UnknownDomain(),

	committeemember.HasQuorum(),
	committeemember.HasQuorum3f1(),
	committeemember.NoQuorumDuplicate(),
	committeemember.QuorumWithDuplicate(),
	committeemember.Valid(),
	committeemember.FaultyNodesMismatch(),
	committeemember.InvalidOperator(),
	committeemember.DuplicateOperator(),
	committeemember.CommitteeIDMismatch(),
	committeemember.UnknownDomain(),

	operator.Valid(),
	operator.ZeroIDOrNil(),

	encryption.SimpleEncrypt(),
	encryption.EncryptBLSSK(),

	validatorconsensusdata.InvalidDuty(),

	validatorconsensusdata.ProposerConsensusDataEncoding(),
	validatorconsensusdata.GloasBlockValidation(),
	validatorconsensusdata.InvalidGloasBlockValidation(),
	validatorconsensusdata.GloasBlockListOverLimitValidation(),
	validatorconsensusdata.GloasBlockAttestingIndicesOverLimitValidation(),
	validatorconsensusdata.NonGloasVersionValidation(),
	validatorconsensusdata.ProposerNoJustifications(),

	validatorconsensusdata.AggregatorConsensusDataEncoding(),
	validatorconsensusdata.AggregatorValidation(),
	validatorconsensusdata.AggregatorNoJustifications(),
	validatorconsensusdata.InvalidAggregatorValidation(),
	validatorconsensusdata.AggregatorNonGloasVersion(),

	validatorconsensusdata.SyncCommitteeContributionConsensusDataEncoding(),
	validatorconsensusdata.SyncCommitteeContributionValidation(),
	validatorconsensusdata.SyncCommitteeContributionNoJustifications(),
	validatorconsensusdata.InvalidSyncCommitteeContributionValidation(),
	validatorconsensusdata.SyncCommitteeContributionNonGloasVersion(),

	validatorconsensusdata.VoluntaryExit(),

	consensusdataproposer.VersionedBlockValidation(),
	consensusdataproposer.VersionedBlockUnknownVersion(),
	consensusdataproposer.VersionedBlockConsensusDataNil(),

	beacon.DepositData(),

	signedssvmsg.Encoding(),
	signedssvmsg.Valid(),
	signedssvmsg.NilSSVMessage(),
	signedssvmsg.EmptySignature(),
	signedssvmsg.ZeroSigner(),
	signedssvmsg.NoSigners(),
	signedssvmsg.NoSignatures(),
	signedssvmsg.SignersAndSignaturesWithDifferentLength(),
	signedssvmsg.NonUniqueSigner(),
	signedssvmsg.InvalidSSVMessageType(),
	signedssvmsg.InvalidSSVMessageRole(),

	duty.MapAttester(),
	duty.MapProposer(),
	duty.MapAggregator(),
	duty.MapSyncCommittee(),
	duty.MapSyncCommitteeContribution(),
	duty.MapValidatorRegistration(),
	duty.MapVoluntaryExit(),
	duty.MapPTCAttester(),
	duty.MapProposerPreferences(),
	duty.MapUnknownRole(),

	duty.Valid(),
	duty.SyncCommitteeZeroCommitteeMetadata(),
	duty.UnknownType(),
	duty.CommitteeIndexOutOfBounds(),

	beaconvote.BeaconVoteEncoding(),
	beaconvote.BeaconVotePreGloasEncoding(),
	beaconvote.Valid(),
	beaconvote.NilCheckpoint(),
	beaconvote.SourceNotLessThanTarget(),
	payloadattestationdata.PayloadAttestationDataEncoding(),
	payloadattestationdata.PayloadAttestationDataInvalidBoolean(),
	payloadattestationmessage.PayloadAttestationMessageEncoding(),
	signedbeaconblock.SignedBeaconBlockEncoding(),
	signedbeaconblock.SignedBeaconBlockDevnet6Encoding(),
	signedbeaconblock.SignedBeaconBlockDevnet8ChainRoot(),
	signedexecutionpayloadbid.SignedExecutionPayloadBidEncoding(),
	blindedexecutionpayloadenvelope.BlindedExecutionPayloadEnvelopeEncoding(),
	blindedexecutionpayloadenvelope.BlindedExecutionPayloadEnvelopeFixedRoot(),
	proposerpreferences.ProposerPreferencesEncoding(),
	signedproposerpreferences.SignedProposerPreferencesEncoding(),
	builderrequestauth.BuilderRequestAuthEncoding(),
	signedbuilderrequestauth.SignedBuilderRequestAuthEncoding(),

	maxmsgsize.MaxConsensusData(),
	maxmsgsize.MaxBeaconVote(),
	maxmsgsize.MaxGloasAttestation(),
	maxmsgsize.MaxAggregatorConsensusData(),
	maxmsgsize.MaxSyncCommitteeContributionConsensusData(),
	maxmsgsize.MaxGloasProposerConsensusDataWithoutDepositRequests(),
	maxmsgsize.MaxQBFTMessageWithNoJustification(),
	maxmsgsize.MaxQBFTMessageWith1Justification(),
	maxmsgsize.MaxQBFTMessageWith2Justification(),
	maxmsgsize.MaxPartialSignatureMessage(),
	maxmsgsize.MaxPartialSignatureMessages(),
	maxmsgsize.MaxPartialSignatureMessagesForPreConsensus(),
	maxmsgsize.MaxSSVMessageFromQBFTMessage(),
	maxmsgsize.MaxSSVMessageFromPartialSignatureMessage(),
	maxmsgsize.MaxSignedSSVMessageFromQBFTMessageWithNoJustification(),
	maxmsgsize.MaxSignedSSVMessageFromQBFTMessageWith1Justification(),
	maxmsgsize.MaxSignedSSVMessageFromQBFTMessageWith2Justification(),
	maxmsgsize.MaxSignedSSVMessageFromPartialSignatureMessages(),

	maxmsgsize.ExpectedPrepareQBFTMessage(),
	maxmsgsize.ExpectedCommitQBFTMessage(),
	maxmsgsize.ExpectedRoundChangeQBFTMessage(),
	maxmsgsize.ExpectedProposalQBFTMessage(),

	maxmsgsize.ExpectedPartialSignatureMessage(),
	maxmsgsize.ExpectedPartialSignatureMessages(),

	maxmsgsize.ExpectedPrepareSignedSSVMessage(),
	maxmsgsize.ExpectedCommitSignedSSVMessage(),
	maxmsgsize.ExpectedDecidedSignedSSVMessage(),
	maxmsgsize.ExpectedRoundChangeSignedSSVMessage(),
	maxmsgsize.ExpectedProposalSignedSSVMessage(),
	maxmsgsize.ExpectedPartialSignatureSignedSSVMessage(),
}
