package types

import (
	"github.com/pkg/errors"
)

const (
	UnmarshalSSZErrorCode int = iota + 1
	FutureMessageErrorCode
	ZeroCommitMessagesErrorCode
	NoRunningDutyErrorCode
	CommitMessageInvalidErrorCode
	CommitMessageTypeWrongErrorCode
	WrongMessageHeightErrorCode
	SignerIsNotInCommitteeErrorCode
	NonUniqueSignerErrorCode
	_ // reserved: retired validator-registration duty
	ValidatorExitNoConsensusDataErrorCode
	UnknownDutyRoleDataErrorCode
	UnknownBlockVersionErrorCode
	IncorrectNumberOfSignaturesErrorCode
	EmptySignatureErrorCode
	NilSSVMessageErrorCode
	NoSignaturesErrorCode
	NoSignersErrorCode
	ZeroSignerNotAllowedErrorCode
	InconsistentSignersErrorCode
	NoPartialSigMessagesErrorCode
	NoRunnerForSlotErrorCode
	SkipConsensusMessageAsInstanceIsDecidedErrorCode
	SkipConsensusMessageAsConsensusHasFinishedErrorCode
	DecodeBeaconVoteErrorCode
	NoBeaconDutiesErrorCode
	NoValidatorSharesErrorCode
	AttestationSourceNotLessThanTargetErrorCode
	CheckpointMismatch
	MessageIDCommitteeIDMismatchErrorCode
	MessageTypeInvalidErrorCode
	MessageRoundInvalidErrorCode
	MessageIdentifierInvalidErrorCode
	ReconstructSignatureErrorCode
	SlashableAttestationErrorCode
	DecidedWrongInstanceErrorCode
	_ // reserved: retired validator-registration runner
	_ // reserved: retired validator-registration runner
	ValidatorExitNoConsensusPhaseErrorCode
	ValidatorExitNoPostConsensusPhaseErrorCode
	SSVMessageHasInvalidSignatureErrorCode
	DutyAlreadyPassedErrorCode
	WrongSigningRootErrorCode
	PartialSigInconsistentSignerErrorCode
	NoDecidedValueErrorCode
	NoRunningConsensusInstanceErrorCode
	ConsensusInstanceNotDecidedErrorCode
	PartialSigMessageInvalidSlotErrorCode
	PartialSigMessageFutureSlotErrorCode
	UnknownValidatorIndexErrorCode
	WrongRootsCountErrorCode
	DutyEpochTooFarFutureErrorCode
	WrongBeaconRoleTypeErrorCode
	WrongValidatorIndexErrorCode
	WrongValidatorPubkeyErrorCode
	InstanceStoppedProcessingMessagesErrorCode
	WrongMessageRoundErrorCode
	MessageAllowsOneSignerOnlyErrorCode
	NoProposalForCurrentRoundErrorCode
	PastRoundErrorCode
	ProposedDataMismatchErrorCode
	RoundChangeNoQuorumErrorCode
	ProposalInvalidErrorCode
	RootHashInvalidErrorCode
	MessageSignatureInvalidErrorCode
	QBFTValueInvalidErrorCode
	PrepareMessageInvalidErrorCode
	JustificationsNoQuorumInvalidErrorCode
	ProposalLeaderInvalidErrorCode
	InstanceAlreadyRunningErrorCode
	StartInstanceErrorCode
	TimeoutInstanceErrorCode

	// Validation errors for protocol-facing core types.
	SSVMessageDataTooLargeErrorCode
	SSVMessageInvalidRoleErrorCode
	InvalidShareErrorCode
	InvalidOperatorErrorCode
	InvalidCommitteeMemberErrorCode
	InvalidValidatorDutyErrorCode
	BeaconVoteNilCheckpointErrorCode
	UnexpectedJustificationErrorCode
	JustificationWithFullDataErrorCode

	CommitteeWrongRoleErrorCode
	CommitteeUnexpectedPartialSigTypeErrorCode
	ProposerBlockSlotMismatchErrorCode
	ProposerBlockProposerIndexMismatchErrorCode
	ProposerDutySlotMismatchErrorCode

	// Gloas (ePBS), SIP #94.
	BeaconVoteInvalidIndexErrorCode
	SlashableProposalErrorCode
	PTCAttesterNoConsensusPhaseErrorCode
	PTCAttesterNoPostConsensusPhaseErrorCode
	PTCAttesterNoObservationErrorCode
	ProposerPreferencesNoConsensusPhaseErrorCode
	ProposerPreferencesNoPostConsensusPhaseErrorCode
	ProposerPreferencesNoPreferenceErrorCode
	RequestAuthNoAuthErrorCode
	PTCAttesterWrongSlotErrorCode
	RequestAuthWrongRootsCountErrorCode
	ProposerPreferencesUnexpectedPartialSigTypeErrorCode
	ProposerBlockSubmitFailedErrorCode
	ProposerEnvelopeSignFailedErrorCode
	ProposerBidSlotMismatchErrorCode
	ProposerBidParentRootMismatchErrorCode
	ProposerPreferencesBroadcastFailedErrorCode
	BeaconVoteSameSlotIndexErrorCode
	ProposerBlockListLimitErrorCode
	ProposerPreferencesTooManyBuilderEntriesErrorCode
	ProposerBidFeeRecipientMismatchErrorCode
	ProposerConsensusDataDecodeErrorCode
	UnknownVersionErrorCode
	AggregatorIndexMismatchErrorCode
	AggregatorDutySlotMismatchErrorCode
	AggregatorAggregateSlotMismatchErrorCode
	SyncCommitteeContributionDutySlotMismatchErrorCode
	SyncCommitteeContributionsEmptyErrorCode
	SyncCommitteeContributionSlotMismatchErrorCode
	SyncCommitteeContributionRepeatedErrorCode
	AggregatorValueTooBigErrorCode

	// Message validation (p2p/validation): the rules a message can fail there.
	MsgValidationUnexpectedConsensusMessageErrorCode
	MsgValidationFullDataTooBigErrorCode
	MsgValidationPartialSigWithFullDataErrorCode
	MsgValidationUnknownPartialSigTypeErrorCode
	MsgValidationPartialSigTypeRoleMismatchErrorCode
	MsgValidationTooManyPartialSigsErrorCode
	MsgValidationInconsistentValidatorIndexErrorCode
	MsgValidationValidatorRegistrationRetiredErrorCode
	MsgValidationSlotAlreadyAdvancedErrorCode
	MsgValidationNoDutyErrorCode
	MsgValidationPartialSigTypeCountErrorCode
	MsgValidationPartialSigAlreadyReceivedErrorCode
	MsgValidationSigningRootNotNewErrorCode
	MsgValidationSigningRootBudgetExceededErrorCode
	MsgValidationEarlyMessageErrorCode
	MsgValidationLateMessageErrorCode
	MsgValidationTooManyDutiesPerEpochErrorCode

	// A submit that the beacon node refuses, after the post-consensus quorum.
	CommitteeAttestationSubmitFailedErrorCode
	CommitteeSyncMessageSubmitFailedErrorCode
	SyncCommitteeContributionSubmitFailedErrorCode

	// errorCodesEnd is one past the last code. TestErrorCodes pins it, so a code added without a row there fails.
	errorCodesEnd
)

type Error struct {
	Code int

	innerErr error
}

func NewError(code int, message string) *Error {
	return &Error{
		Code:     code,
		innerErr: errors.New(message), // nolint:staticcheck
	}
}

func WrapError(code int, err error) *Error {
	return &Error{
		Code:     code,
		innerErr: err,
	}
}

func (e Error) Error() string {
	return e.innerErr.Error()
}

func (e Error) Is(target error) bool {
	var err *Error
	ok := errors.As(target, &err)
	return ok
}
