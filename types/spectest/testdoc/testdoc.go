package testdoc

// DepositDataSpecTest
const DepositDataSpecTestType = "Beacon deposit data: validation of validator registration and signing root generation"

// Documentation for DepositDataSpecTest
const DepositDataTestDoc = "Generate a deposit data with the given validator public key, withdrawal credentials, and fork version, and verify the signing root"

// BeaconVoteEncodingSpecTest
const BeaconVoteEncodingSpecTestType = "Beacon vote encoding: validation of beacon vote encoding"

// Documentation for BeaconVoteEncodingSpecTest
const BeaconVoteEncodingTestDoc = "Test encoding and decoding of BeaconVote (SIP #94 §2) with hash tree root verification"
const BeaconVotePreGloasEncodingTestDoc = "Test that the pre-Gloas 112-byte encoding of a vote, without its AttestationDataIndex, does not decode as the 120-byte BeaconVote (SIP #94 §2)"

// PayloadAttestationDataEncodingSpecTest
const PayloadAttestationDataEncodingSpecTestType = "Payload attestation data encoding: validation of payload attestation data encoding"

// Documentation for PayloadAttestationDataEncodingSpecTest
const PayloadAttestationDataEncodingTestDoc = "Test encoding and decoding of PayloadAttestationData (SIP #94 §3) with hash tree root verification"
const PayloadAttestationDataInvalidBooleanTestDoc = "Test that a PayloadAttestationData whose payload_present byte is neither 0 nor 1 does not decode"

// PayloadAttestationMessageEncodingSpecTest
const PayloadAttestationMessageEncodingSpecTestType = "Payload attestation message encoding: validation of payload attestation message encoding"

// Documentation for PayloadAttestationMessageEncodingSpecTest
const PayloadAttestationMessageEncodingTestDoc = "Test encoding and decoding of PayloadAttestationMessage (SIP #94 §3) with hash tree root verification"

// SignedBeaconBlockEncodingSpecTest
const SignedBeaconBlockEncodingSpecTestType = "Signed beacon block encoding: validation of Gloas signed beacon block encoding"

// Documentation for SignedBeaconBlockEncodingSpecTest
const SignedBeaconBlockEncodingTestDoc = "Test encoding and decoding of a Gloas SignedBeaconBlock (SIP #94 §4) with its ePBS body fields populated, with hash tree root verification"
const SignedBeaconBlockDevnet6EncodingTestDoc = "Test encoding and decoding of a real Gloas SignedBeaconBlock from lighthouse v8.2.0 (glamsterdam-devnet-6): the codec must byte-round-trip a real CL wire format"

// SignedExecutionPayloadBidEncodingSpecTest
const SignedExecutionPayloadBidEncodingSpecTestType = "Signed execution payload bid encoding: validation of Gloas signed execution payload bid encoding"

// Documentation for SignedExecutionPayloadBidEncodingSpecTest
const SignedExecutionPayloadBidEncodingTestDoc = "Test encoding and decoding of a Gloas SignedExecutionPayloadBid (SIP #94 §4) with hash tree root verification"

// BlindedExecutionPayloadEnvelopeEncodingSpecTest
const BlindedExecutionPayloadEnvelopeEncodingSpecTestType = "Blinded execution payload envelope encoding: validation of Gloas blinded execution payload envelope encoding"

// Documentation for BlindedExecutionPayloadEnvelopeEncodingSpecTest
const BlindedExecutionPayloadEnvelopeEncodingTestDoc = "Test encoding and decoding of a Gloas BlindedExecutionPayloadEnvelope (SIP #94 §6) with hash tree root verification"
const BlindedExecutionPayloadEnvelopeFixedRootTestDoc = "Test the hash tree root of the blinded form of a populated full Gloas envelope against a fixed root computed outside this repository from the full envelope (SIP #94 §6: blinded-to-full root equivalence tested against a fixed expected root)"

// ProposerPreferencesEncodingSpecTest
const ProposerPreferencesEncodingSpecTestType = "Proposer preferences encoding: validation of proposer preferences encoding"

// Documentation for ProposerPreferencesEncodingSpecTest
const ProposerPreferencesEncodingTestDoc = "Test encoding and decoding of ProposerPreferences (SIP #94 §5) with hash tree root verification"

// SignedProposerPreferencesEncodingSpecTest
const SignedProposerPreferencesEncodingSpecTestType = "Signed proposer preferences encoding: validation of signed proposer preferences encoding"

// Documentation for SignedProposerPreferencesEncodingSpecTest
const SignedProposerPreferencesEncodingTestDoc = "Test encoding and decoding of SignedProposerPreferences (SIP #94 §5) with hash tree root verification"

// BuilderRequestAuthEncodingSpecTest
const BuilderRequestAuthEncodingSpecTestType = "Builder request auth encoding: validation of builder request auth encoding"

// Documentation for BuilderRequestAuthEncodingSpecTest
const BuilderRequestAuthEncodingTestDoc = "Test encoding and decoding of BuilderRequestAuth (SIP #94 §5) with hash tree root verification"

// SignedBuilderRequestAuthEncodingSpecTest
const SignedBuilderRequestAuthEncodingSpecTestType = "Signed builder request auth encoding: validation of signed builder request auth encoding"

// Documentation for SignedBuilderRequestAuthEncodingSpecTest
const SignedBuilderRequestAuthEncodingTestDoc = "Test encoding and decoding of SignedBuilderRequestAuth (SIP #94 §5) with hash tree root verification"

// CommitteeMemberTest
const CommitteeMemberTestType = "Committee member: validation of committee member quorum requirements"

// Documentation for CommitteeMemberTest
const HasQuorum3f1TestDoc = "Test that committee member has quorum with 3f+1 unique signers (full committee) should be accepted"
const HasQuorumTestDoc = "Test that committee member has quorum with 2f+1 unique signers should be accepted"
const NoQuorumDuplicateTestDoc = "Test that committee member has no quorum when signers include duplicates should be rejected"
const QuorumWithDuplicateTestDoc = "Test that committee member has quorum with 2f+1 unique signers even when duplicates are present should be accepted"

// DutySpecTest
const DutySpecTestType = "Duty: validation of beacon role to runner role conversion"

// Documentation for DutySpecTest
const MapAggregatorTestDoc = "Test mapping of BNRoleAggregator"
const MapAttesterTestDoc = "Test mapping of BNRoleAttester"
const MapProposerTestDoc = "Test mapping of BNRoleProposer"
const MapSyncCommitteeContributionTestDoc = "Test mapping of BNRoleSyncCommitteeContribution"
const MapSyncCommitteeTestDoc = "Test mapping of BNRoleSyncCommittee"
const MapUnknownRoleTestDoc = "Test mapping of an unknown role"
const MapVoluntaryExitTestDoc = "Test mapping of BNRoleVoluntaryExit"
const MapValidatorRegistrationTestDoc = "Test that the validator-registration duty, deprecated at Gloas (SIP #94 §5), maps to no runner"
const MapPTCAttesterTestDoc = "Test mapping of BNRolePTCAttester"
const MapProposerPreferencesTestDoc = "Test mapping of BNRoleProposerPreferences"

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
const StructureSizeTestMaxAggregatorCommitteeConsensusDataDoc = "Test the maximum size of an aggregator committee consensus data with maximum SSZ data"
const StructureSizeTestMaxGloasAttestationDoc = "Test the encoded size of the largest Gloas attestation the beacon chain produces: aggregation bits for every validator of every committee of a slot"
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

// ShareTest
const ShareTestType = "Share: testing message signing and quorum verification"

// ShareTestType has no tests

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

// ValAggregatorCommitteeConsensusDataTest
const AggregatorCommitteeConsensusDataTestType = "Aggregator committee consensus data: validation of aggregator committee consensus data"

// AggregatorCommitteeConsensusDataEncodingTest
const AggregatorCommitteeConsensusDataEncodingTestType = "Aggregator committee consensus data encoding"

const AggregatorCommitteeConsensusDataTestInvalidNoValidatorsDoc = "Test validation error for invalid agg committee consensus data with no validators"
const AggregatorCommitteeConsensusDataTestDuplicatedCommitteeIndexDoc = "Test validation error for invalid agg committee consensus data with duplicated committee index"
const AggregatorCommitteeConsensusDataTestMissingCommitteeIndexDoc = "Test validation error for invalid agg committee consensus data with missing committee index"
const AggregatorCommitteeConsensusDataTestUnusedCommitteeIndexDoc = "Test validation error for invalid agg committee consensus data with unused committee index"
const AggregatorCommitteeConsensusDataTestInvalidAttestationDecodingDoc = "Test validation error for invalid agg committee consensus data with attestation decoding error"
const AggregatorCommitteeConsensusDataTestInvalidNonGloasVersionDoc = "Test validation error for invalid agg committee consensus data whose version is not Gloas"
const AggregatorCommitteeConsensusDataTestInvalidCommitteeIndexLenDoc = "Test validation error for invalid agg committee consensus data with wrong committee index length"
const AggregatorCommitteeConsensusDataTestInvalidContributionLenDoc = "Test validation error for invalid agg committee consensus data with wrong contribution length"
const AggregatorCommitteeConsensusDataTestInvalidDuplicatedSubnetDoc = "Test validation error for invalid agg committee consensus data with duplicated subnet"
const AggregatorCommitteeConsensusDataTestInvalidSubnetMismatchDoc = "Test validation error for invalid agg committee consensus data with subnet mismatch"
const AggregatorCommitteeConsensusDataTestMissingSubnetDoc = "Test validation error for invalid agg committee consensus data with missing subnet"
const AggregatorCommitteeConsensusDataTestUnusedSubnetDoc = "Test validation error for invalid agg committee consensus data with unused subnet"
const AggregatorCommitteeConsensusDataTestAggregatorNoJustificationsDoc = "Test aggregator agg committee consensus data with no pre-consensus justifications"
const AggregatorCommitteeConsensusDataTestAggregatorValidationDoc = "Test validation of valid agg committee consensus data with AggregateAndProof"
const AggregatorCommitteeConsensusDataTestSyncCommitteeContributionValidationDoc = "Test validation of valid agg committee consensus data with sync committee contribution"
const AggregatorCommitteeConsensusDataTestSyncCommitteeContributionNoJustificationsDoc = "Test sync committee contribution agg committee consensus data with no sync committee contribution pre-consensus justifications"

// ProposerConsensusDataTest
const ProposerConsensusDataTestType = "Validator consensus data: validation of validator consensus data"

// Documentation for ProposerConsensusDataTest
const ProposerConsensusDataTestGloasBlockDoc = "Test validation of valid consensus data with Gloas block"
const ProposerConsensusDataTestInvalidGloasBlockDoc = "Test validation error for invalid consensus data with empty Gloas proposal data"
const ProposerConsensusDataTestGloasBlockListOverLimitDoc = "Test validation error for consensus data whose Gloas block holds a list over its limit"
const ProposerConsensusDataTestGloasBlockAttestingIndicesOverLimitDoc = "Test validation error for consensus data whose Gloas block has an attester slashing with an attestation over the attesting-indices limit"
const ProposerConsensusDataTestNonGloasVersionDoc = "Test validation error for consensus data whose version is not Gloas"
const ProposerConsensusDataTestProposerNoJustificationsDoc = "Test proposer consensus data with no pre-consensus justifications"
const ProposerConsensusDataTestVoluntaryExitDoc = "Test validation error for voluntary exit consensus data which has no consensus data"
const ProposerConsensusDataTestInvalidDutyDoc = "Test validation error for consensus data with unknown duty role"

// ProposerConsensusDataEncodingTest
const ProposerConsensusDataEncodingTestType = "Validator consensus data encoding"

// Documentation for ProposerConsensusDataEncodingTest
const ProposerConsensusDataEncodingTestProposerDoc = "Test encoding and decoding of proposer consensus data with Gloas block"

// AggregatorCommitteeConsensusDataEncodingTest
const AggregatorCommitteeConsensusDataEncodingTestAggregatorDoc = "Test encoding and decoding of aggregator consensus data"
const AggregatorCommitteeConsensusDataEncodingTestSyncCommitteeContributionDoc = "Test encoding and decoding of sync committee contribution consensus data"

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
