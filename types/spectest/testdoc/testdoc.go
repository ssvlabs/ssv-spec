package testdoc

// DepositDataSpecTest
const DepositDataSpecTestType = "Beacon deposit data: validation of validator registration and signing root generation"

// Documentation for DepositDataSpecTest
const DepositDataTestDoc = "Generate a deposit data with the given validator public key, withdrawal credentials, and fork version, and verify the signing root"

// BeaconVoteEncodingSpecTest
const BeaconVoteEncodingSpecTestType = "Beacon vote encoding: validation of beacon vote encoding"

// Documentation for BeaconVoteEncodingSpecTest
const BeaconVoteEncodingTestDoc = "Test encoding and decoding of BeaconVote (SIP #94 §2) with hash tree root verification"

// BeaconVoteValidationTest
const BeaconVoteValidationTestType = "Beacon vote validation: validation of beacon vote checkpoints"

// Documentation for BeaconVoteValidationTest
const BeaconVoteValidationValidDoc = "Test that a beacon vote with source epoch below target epoch is accepted"
const BeaconVoteValidationNilCheckpointDoc = "Test validation error for a nil beacon vote and beacon votes with a nil source and/or target checkpoint"
const BeaconVoteValidationSourceNotLessThanTargetDoc = "Test validation error for beacon votes whose source epoch is greater than or equal to the target epoch"

// CommitteeMemberTest
const CommitteeMemberTestType = "Committee member: validation of committee member quorum requirements"

// Documentation for CommitteeMemberTest
const HasQuorum3f1TestDoc = "Test that committee member has quorum with 3f+1 unique signers (full committee) should be accepted"
const HasQuorumTestDoc = "Test that committee member has quorum with 2f+1 unique signers should be accepted"
const NoQuorumDuplicateTestDoc = "Test that committee member has no quorum when signers include duplicates should be rejected"
const QuorumWithDuplicateTestDoc = "Test that committee member has quorum with 2f+1 unique signers even when duplicates are present should be accepted"

// CommitteeMemberValidationTest
const CommitteeMemberValidationTestType = "Committee member validation: validation of committee member fields and committee"

// Documentation for CommitteeMemberValidationTest
const CommitteeMemberValidationValidDoc = "Test that a valid committee member is accepted for every known domain type"
const CommitteeMemberValidationFaultyNodesMismatchDoc = "Test validation error for a committee member whose FaultyNodes doesn't satisfy n == 3f+1"
const CommitteeMemberValidationInvalidOperatorDoc = "Test validation error for committee members with a committee operator that has ID 0 or is nil"
const CommitteeMemberValidationDuplicateOperatorDoc = "Test validation error for a committee member whose committee repeats an operator ID"
const CommitteeMemberValidationCommitteeIDMismatchDoc = "Test validation error for a committee member whose CommitteeID doesn't match its committee's operator IDs"
const CommitteeMemberValidationUnknownDomainDoc = "Test validation error for a committee member with a domain type not defined in the spec"

// OperatorValidationTest
const OperatorValidationTestType = "Operator validation: validation of operator fields"

// Documentation for OperatorValidationTest
const OperatorValidationValidDoc = "Test that a valid operator is accepted"
const OperatorValidationZeroIDOrNilDoc = "Test validation error for an operator that has ID 0 or is nil"

// DutySpecTest
const DutySpecTestType = "Duty: validation of beacon role to runner role conversion"

// Documentation for DutySpecTest
const MapAggregatorTestDoc = "Test mapping of BNRoleAggregator"
const MapAttesterTestDoc = "Test mapping of BNRoleAttester"
const MapProposerTestDoc = "Test mapping of BNRoleProposer"
const MapSyncCommitteeContributionTestDoc = "Test mapping of BNRoleSyncCommitteeContribution"
const MapSyncCommitteeTestDoc = "Test mapping of BNRoleSyncCommittee"
const MapUnknownRoleTestDoc = "Test mapping of an unknown role"
const MapValidatorRegistrationTestDoc = "Test that the validator-registration duty, deprecated at Gloas (SIP #94 §5), maps to no runner"
const MapVoluntaryExitTestDoc = "Test mapping of BNRoleVoluntaryExit"
const MapPTCAttesterTestDoc = "Test mapping of BNRolePTCAttester"
const MapProposerPreferencesTestDoc = "Test mapping of BNRoleProposerPreferences"

// ValidatorDutyValidationTest
const ValidatorDutyValidationTestType = "Validator duty validation: validation of validator duty fields"

// Documentation for ValidatorDutyValidationTest
const ValidatorDutyValidationValidDoc = "Test that a valid attester validator duty is accepted"
const ValidatorDutyValidationSyncCommitteeZeroCommitteeMetadataDoc = "Test that sync committee and sync committee contribution duties are accepted with zero CommitteeLength and ValidatorCommitteeIndex"
const ValidatorDutyValidationUnknownTypeDoc = "Test validation error for a validator duty whose beacon role doesn't map to a runner role"
const ValidatorDutyValidationCommitteeIndexOutOfBoundsDoc = "Test validation error for an attester duty whose ValidatorCommitteeIndex is not below CommitteeLength"

// EncryptionSpecTest
const EncryptionSpecTestType = "Encryption: validation of public/private key operations and message encryption/decryption"

// Documentation for EncryptionSpecTest
const EncryptBLSSKTestDoc = "Test encryption of BLS secret key using RSA key pair"
const EncryptSimpleTestDoc = "Test simple RSA encryption of plain text message"

// MaxMsgSizeTest
const MaxMsgSizeTestType = "Max message size: validation of message size"

// Documentation for MaxMsgSizeTest
const MaxMsgSizeTestMaxConsensusDataDoc = "Test the maximum size of validator consensus data with maximum SSZ data"
const MaxMsgSizeTestMaxBeaconVoteDoc = "Test the maximum size of a beacon vote with source and target checkpoints"
const MaxMsgSizeTestMaxQBFTMessageWithNoJustificationDoc = "Test the maximum size of a QBFT message with no justifications"
const MaxMsgSizeTestMaxQBFTMessageWith1JustificationDoc = "Test the maximum size of a QBFT message with 1 justification"
const MaxMsgSizeTestMaxQBFTMessageWith2JustificationDoc = "Test the maximum size of a QBFT message with 2 justifications"

// StructureSizeTest
const StructureSizeTestType = "Structure size: validation of structure size"

// Documentation for StructureSizeTest
const StructureSizeTestExpectedPartialSignatureMessageDoc = "Test the expected size of a single partial signature message"
const StructureSizeTestExpectedPartialSignatureMessagesDoc = "Test the expected size of partial signature messages collection with 1 message"
const StructureSizeTestExpectedPrepareQBFTMessageDoc = "Test the expected size of a prepare QBFT message with no justifications"
const StructureSizeTestExpectedCommitQBFTMessageDoc = "Test the expected size of a commit QBFT message with no justifications"
const StructureSizeTestExpectedRoundChangeQBFTMessageDoc = "Test the expected size of a round change QBFT message with 3 round change justifications"
const StructureSizeTestExpectedProposalQBFTMessageDoc = "Test the expected size of a proposal QBFT message with 3 round change and 3 prepare justifications"
const StructureSizeTestExpectedPrepareSignedSSVMessageDoc = "Test the expected size of a SignedSSVMessage containing a prepare QBFT message"
const StructureSizeTestExpectedCommitSignedSSVMessageDoc = "Test the expected size of a SignedSSVMessage containing a commit QBFT message"
const StructureSizeTestExpectedDecidedSignedSSVMessageDoc = "Test the expected size of a SignedSSVMessage containing a decided QBFT message with 3 signers"
const StructureSizeTestExpectedRoundChangeSignedSSVMessageDoc = "Test the expected size of a SignedSSVMessage containing a round change QBFT message with 3 justifications"
const StructureSizeTestExpectedProposalSignedSSVMessageDoc = "Test the expected size of a SignedSSVMessage containing a proposal QBFT message with 3 justifications and full data"
const StructureSizeTestExpectedPartialSignatureSignedSSVMessageDoc = "Test the expected size of a SignedSSVMessage containing partial signature messages with full data"
const StructureSizeTestMaxBeaconVoteDoc = "Test the maximum size of a beacon vote with source and target checkpoints"
const StructureSizeTestMaxConsensusDataDoc = "Test the maximum size of a validator consensus data with maximum SSZ data"
const StructureSizeTestMaxPartialSignatureMessageDoc = "Test the maximum size of a single partial signature message"
const StructureSizeTestMaxPartialSignatureMessagesDoc = "Test the maximum size of partial signature messages collection"
const StructureSizeTestMaxPartialSignatureMessagesForPreConsensusDoc = "Test the maximum size of partial signature messages for pre-consensus phase"
const StructureSizeTestMaxQBFTMessageWithNoJustificationDoc = "Test the maximum size of a QBFT message with no justifications"
const StructureSizeTestMaxQBFTMessageWith1JustificationDoc = "Test the maximum size of a QBFT message with 1 justification"
const StructureSizeTestMaxQBFTMessageWith2JustificationDoc = "Test the maximum size of a QBFT message with 2 justifications"
const StructureSizeTestMaxSignedSSVMessageFromQBFTWithNoJustificationDoc = "Test the maximum size of a SignedSSVMessage containing a QBFT message with no justifications"
const StructureSizeTestMaxSignedSSVMessageFromQBFTWith1JustificationDoc = "Test the maximum size of a SignedSSVMessage containing a QBFT message with 1 justification"
const StructureSizeTestMaxSignedSSVMessageFromQBFTWith2JustificationDoc = "Test the maximum size of a SignedSSVMessage containing a QBFT message with 2 justifications and full data"
const StructureSizeTestMaxSignedSSVMessageFromPartialSignatureMessagesDoc = "Test the maximum size of a SignedSSVMessage containing partial signature messages"
const StructureSizeTestMaxSSVMessageFromQBFTMessageDoc = "Test the maximum size of an SSVMessage containing a QBFT message with 2 justifications"
const StructureSizeTestMaxSSVMessageFromPartialSignatureMessagesDoc = "Test the maximum size of an SSVMessage containing partial signature messages"

// ShareValidationTest
const ShareValidationTestType = "Share validation: validation of share fields and committee"

// Documentation for ShareValidationTest
const ShareValidationValidDoc = "Test that a valid share is accepted for every known domain type"
const ShareValidationZeroValidatorPubKeyDoc = "Test validation error for a share with an all-zero validator public key"
const ShareValidationUnknownDomainDoc = "Test validation error for a share with a domain type not defined in the spec"

// SSVMessageTest
const SSVMessageTestType = "SSV message validation: testing message ID ownership and routing logic"

// Documentation for SSVMessageTest
const SSVMessageTestBelongsDoc = "Test that message IDs with matching validator public key belong to the validator"
const SSVMessageTestDoesNotBelongDoc = "Test that message IDs with non-matching validator public key do not belong to the validator"

// SignedSSVMessageTest
const SignedSSVMessageTestType = "Signed SSV message: validation of signed SSV message"

// Documentation for SignedSSVMessageTest
const SignedSSVMessageTestValidDoc = "Test validation of a valid signed SSV message with proper RSA signature"
const SignedSSVMessageTestEmptySignatureDoc = "Test validation error for signed SSV message with empty signature"
const SignedSSVMessageTestSignersAndSignaturesWithDifferentLengthDoc = "Test validation error for signed SSV message with different number of signers and signatures"
const SignedSSVMessageTestNonUniqueSignerDoc = "Test validation error for signed SSV message with non-unique signers"
const SignedSSVMessageTestNoSignaturesDoc = "Test validation error for signed SSV message with no signatures"
const SignedSSVMessageTestZeroSignerDoc = "Test validation error for signed SSV message with zero signer ID"
const SignedSSVMessageTestNoSignersDoc = "Test validation error for signed SSV message with no signers"
const SignedSSVMessageTestNilSSVMessageDoc = "Test validation error for signed SSV message with nil SSVMessage"
const SignedSSVMessageTestInvalidSSVMessageTypeDoc = "Test validation error for signed SSV message whose SSVMessage has an unknown message type"
const SignedSSVMessageTestInvalidSSVMessageRoleDoc = "Test validation error for signed SSV message whose SSVMessage MsgID encodes a negative (unknown) role"

// MsgSpecTest
const MsgSpecTestType = "Partial signature messages: validation of partial signature messages"

// Documentation for MsgSpecTest
const MsgSpecTestInvalidMsgDoc = "Test validation error when partial signature messages contain invalid message with inconsistent signers"
const MsgSpecTestInconsistentSignedMessageDoc = "Test validation error when signed partial signature message contains messages from different signers"
const MsgSpecTestMessageSigner0Doc = "Test validation error when partial signature message has signer ID 0 which is not allowed"
const MsgSpecTestNoMsgsDoc = "Test validation error when partial signature messages contain no messages"
const MsgSpecTestPartialRootValidDoc = "Test validation of partial signature message with 32-byte signing root"
const MsgSpecTestPartialSigValidDoc = "Test validation of partial signature message with 96-byte signature length"
const MsgSpecTestSigValidDoc = "Test validation of signed post consensus message with 96-byte signature length"
const MsgSpecTestValidContributionProofMetaDataDoc = "Test validation of partial signature message with contribution proof metadata type"

// PartialSignatureMessageEncodingTest
const PartialSignatureMessageEncodingTestType = "Partial signature messages encoding: validation of partial signature messages encoding"

// Documentation for PartialSignatureMessageEncodingTest
const PartialSignatureMessageEncodingTestDoc = "Test encoding and decoding of partial signature messages with hash tree root verification"

// SSZSpecTest

// Documentation for SSZSpecTest

// ValidatorConsensusDataTest
const ValidatorConsensusDataTestType = "Validator consensus data: validation of validator consensus data"

// Documentation for ValidatorConsensusDataTest
const ValidatorConsensusDataTestAggregatorNoJustificationsDoc = "Test validation of aggregator consensus data (Gloas AggregateAndProof) without pre-consensus justifications"
const ValidatorConsensusDataTestAggregatorValidationDoc = "Test validation of valid aggregator consensus data (Gloas AggregateAndProof)"
const ValidatorConsensusDataTestProposerNoJustificationsDoc = "Test proposer consensus data with no pre-consensus justifications"
const ValidatorConsensusDataTestSyncCommitteeContributionValidationDoc = "Test validation of valid consensus data with sync committee contribution"
const ValidatorConsensusDataTestSyncCommitteeContributionNoJustificationsDoc = "Test sync committee contribution consensus data with no sync committee contribution pre-consensus justifications"
const ValidatorConsensusDataTestVoluntaryExitDoc = "Test validation error for voluntary exit consensus data which has no consensus data"
const ValidatorConsensusDataTestInvalidAggregatorDoc = "Test validation of aggregator consensus data whose data does not decode as a Gloas AggregateAndProof"
const ValidatorConsensusDataTestInvalidDutyDoc = "Test validation error for consensus data with unknown duty role"
const ValidatorConsensusDataTestInvalidSyncCommitteeContributionDoc = "Test validation error for invalid consensus data with sync committee contribution using incorrect data"

// ValidatorConsensusDataEncodingTest
const ValidatorConsensusDataEncodingTestType = "Validator consensus data encoding"

// Documentation for ValidatorConsensusDataEncodingTest
const ValidatorConsensusDataEncodingTestProposerDoc = "Test encoding and decoding of proposer consensus data with Gloas block"
const ValidatorConsensusDataEncodingTestAggregatorDoc = "Test encoding and decoding of aggregator consensus data (Gloas AggregateAndProof)"
const ValidatorConsensusDataEncodingTestSyncCommitteeContributionDoc = "Test encoding and decoding of sync committee contribution consensus data"

// ShareEncodingTest
const ShareEncodingTestType = "Share encoding"

// Documentation for ShareEncodingTest
const ShareEncodingTestDoc = "Test encoding and decoding of share with hash tree root verification"

// SSVMessageEncodingTest
const SSVMessageEncodingTestType = "SSV message encoding"

// Documentation for SSVMessageEncodingTest
const SSVMessageEncodingTestDoc = "Test encoding and decoding of SSVMessage with hash tree root verification"

// SignedSSVMessageEncodingTest
const SignedSSVMessageEncodingTestType = "Signed SSV message encoding: validation of signed SSV message encoding"

// Documentation for SignedSSVMessageEncodingTest
const SignedSSVMessageEncodingTestDoc = "Test encoding of a signed SSV message to bytes"

// ProposerSpecTest
const ProposerSpecTestType = "Proposer: validation of proposer consensus data"

// Documentation for ProposerSpecTest
const ProposerSpecTestVersionedBlockValidationDoc = "Test validation of valid consensus data with versioned Gloas block"
const ProposerSpecTestVersionedBlockUnknownVersionDoc = "Test validation error for consensus data with unknown block version"
const ProposerSpecTestVersionedBlockConsensusDataNilDoc = "Test validation error for consensus data with nil block data"

// Gloas (ePBS), SIP #94
const BeaconVotePreGloasEncodingTestDoc = "Test that the pre-Gloas 112-byte encoding of a vote, without its AttestationDataIndex, does not decode as the 120-byte BeaconVote (SIP #94 §2)"
const PayloadAttestationDataEncodingSpecTestType = "Payload attestation data encoding: validation of payload attestation data encoding"
const PayloadAttestationDataEncodingTestDoc = "Test encoding and decoding of PayloadAttestationData (SIP #94 §3) with hash tree root verification"
const PayloadAttestationDataInvalidBooleanTestDoc = "Test that a PayloadAttestationData whose payload_present byte is neither 0 nor 1 does not decode"
const PayloadAttestationMessageEncodingSpecTestType = "Payload attestation message encoding: validation of payload attestation message encoding"
const PayloadAttestationMessageEncodingTestDoc = "Test encoding and decoding of PayloadAttestationMessage (SIP #94 §3) with hash tree root verification"
const SignedBeaconBlockEncodingSpecTestType = "Signed beacon block encoding: validation of Gloas signed beacon block encoding"
const SignedBeaconBlockEncodingTestDoc = "Test encoding and decoding of a Gloas SignedBeaconBlock (SIP #94 §4) with its ePBS body fields populated, with hash tree root verification"
const SignedBeaconBlockDevnet6EncodingTestDoc = "Test encoding and decoding of a real Gloas SignedBeaconBlock from lighthouse v8.2.0 (glamsterdam-devnet-6): the codec must byte-round-trip a real CL wire format"
const SignedBeaconBlockDevnet8ChainRootTestDoc = "Test encoding and decoding of a real Gloas SignedBeaconBlock from glamsterdam-devnet-8 (slot 144352), whose attestation, payload-attestation and bid-commitment lists are non-empty, against a fixed root derived from the chain's block root by SHA-256 alone: the hash of the block root followed by the signature's root"
const SignedExecutionPayloadBidEncodingSpecTestType = "Signed execution payload bid encoding: validation of Gloas signed execution payload bid encoding"
const SignedExecutionPayloadBidEncodingTestDoc = "Test encoding and decoding of a Gloas SignedExecutionPayloadBid (SIP #94 §4) with hash tree root verification"
const BlindedExecutionPayloadEnvelopeEncodingSpecTestType = "Blinded execution payload envelope encoding: validation of Gloas blinded execution payload envelope encoding"
const BlindedExecutionPayloadEnvelopeEncodingTestDoc = "Test encoding and decoding of a Gloas BlindedExecutionPayloadEnvelope (SIP #94 §6) with hash tree root verification"
const ProposerPreferencesEncodingSpecTestType = "Proposer preferences encoding: validation of proposer preferences encoding"
const ProposerPreferencesEncodingTestDoc = "Test encoding and decoding of ProposerPreferences (SIP #94 §5) with hash tree root verification"
const SignedProposerPreferencesEncodingSpecTestType = "Signed proposer preferences encoding: validation of signed proposer preferences encoding"
const SignedProposerPreferencesEncodingTestDoc = "Test encoding and decoding of SignedProposerPreferences (SIP #94 §5) with hash tree root verification"
const BuilderRequestAuthEncodingSpecTestType = "Builder request auth encoding: validation of builder request auth encoding"
const BuilderRequestAuthEncodingTestDoc = "Test encoding and decoding of BuilderRequestAuth (SIP #94 §5) with hash tree root verification"
const SignedBuilderRequestAuthEncodingSpecTestType = "Signed builder request auth encoding: validation of signed builder request auth encoding"
const SignedBuilderRequestAuthEncodingTestDoc = "Test encoding and decoding of SignedBuilderRequestAuth (SIP #94 §5) with hash tree root verification"
const StructureSizeTestMaxGloasAttestationDoc = "Test the encoded size of the largest Gloas attestation the beacon chain produces: aggregation bits for every validator of every committee of a slot"
const StructureSizeTestMaxAggregatorConsensusDataDoc = "Test the size of the largest aggregator value, the limit on the full data of an aggregator's consensus message: an aggregate and proof whose aggregate has 131072 bytes of aggregation bits"
const StructureSizeTestMaxSyncCommitteeContributionConsensusDataDoc = "Test the size of the largest sync committee contribution value, the limit on the full data of the role's consensus message: 13 contributions"
const StructureSizeTestMaxGloasProposerConsensusDataWithoutDepositRequestsDoc = "Test the size of the proposer value holding the largest Gloas proposal the beacon chain accepts whose parent payload holds no deposit requests: every limited list of the block at its limit"
const ValidatorConsensusDataTestGloasBlockDoc = "Test validation of valid consensus data with Gloas block"
const ValidatorConsensusDataTestInvalidGloasBlockDoc = "Test validation error for invalid consensus data with empty Gloas proposal data"
const ValidatorConsensusDataTestGloasBlockListOverLimitDoc = "Test validation error for consensus data whose Gloas block holds a list over its limit"
const ValidatorConsensusDataTestGloasBlockAttestingIndicesOverLimitDoc = "Test validation error for consensus data whose Gloas block has an attester slashing with an attestation over the attesting-indices limit"
const ValidatorConsensusDataTestNonGloasVersionDoc = "Test validation error for consensus data whose version is not Gloas"
const ValidatorConsensusDataTestAggregatorNonGloasVersionDoc = "Test that aggregator consensus data whose Version is not Gloas is rejected, though its AggregateAndProof decodes"
const ValidatorConsensusDataTestSyncCommitteeContributionNonGloasVersionDoc = "Test that sync committee contribution consensus data whose Version is not Gloas is rejected, though its contributions decode"
const BlindedExecutionPayloadEnvelopeFixedRootTestDoc = "Test the hash tree root of the blinded form of a populated full Gloas envelope against a fixed root computed outside this repository from the full envelope (SIP #94 §6: blinded-to-full root equivalence tested against a fixed expected root)"
