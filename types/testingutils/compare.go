package testingutils

import (
	"encoding/hex"
	"fmt"
	"testing"

	"github.com/attestantio/go-eth2-client/spec/phase0"
	"github.com/pkg/errors"
	"github.com/ssvlabs/ssv-spec/types"
	"github.com/stretchr/testify/require"
)

func filterPartialSigs(messages []*types.SSVMessage) []*types.SSVMessage {
	ret := make([]*types.SSVMessage, 0)
	for _, msg := range messages {
		if msg.MsgType != types.SSVPartialSignatureMsgType {
			continue
		}
		ret = append(ret, msg)
	}
	return ret
}

func ComparePartialSignatureOutputMessages(t *testing.T, expectedMessages []*types.PartialSignatureMessages, broadcastedSignedMsgs []*types.SignedSSVMessage, committee []*types.Operator) {

	require.NoError(t, VerifyListOfSignedSSVMessages(broadcastedSignedMsgs, committee))

	broadcastedMsgs := ConvertBroadcastedMessagesToSSVMessages(broadcastedSignedMsgs)

	broadcastedMsgs = filterPartialSigs(broadcastedMsgs)
	require.Len(t, broadcastedMsgs, len(expectedMessages))

	for index, msg := range broadcastedMsgs {

		msg1 := &types.PartialSignatureMessages{}
		require.NoError(t, msg1.Decode(msg.Data))

		msg2 := expectedMessages[index]

		err := ComparePartialSignatureMessages(msg1, msg2)
		require.NoError(t, err)
	}
}

// OutputMessageID returns the MessageID a duty's partial-signature messages go out under: the duty's runner role
// with the validator's public key for a validator duty, or with the committee's ID for a committee duty. It is
// derived from the duty and the share, not read from the runner, so comparing with it checks the runner's own.
func OutputMessageID(share *types.Share, duty types.Duty) types.MessageID {
	if validatorDuty, ok := duty.(*types.ValidatorDuty); ok {
		return types.NewValidatorMsgID(share.DomainType, types.ValidatorPK(validatorDuty.PubKey), duty.RunnerRole())
	}
	operatorIDs := make([]types.OperatorID, 0, len(share.Committee))
	for _, member := range share.Committee {
		operatorIDs = append(operatorIDs, member.Signer)
	}
	return types.NewCommitteeMsgID(share.DomainType, types.GetCommitteeID(operatorIDs), duty.RunnerRole())
}

// ComparePartialSignatureOutputMessageIDs checks that every broadcast partial-signature message carries the
// expected MessageID.
func ComparePartialSignatureOutputMessageIDs(t *testing.T, expected types.MessageID, broadcastedSignedMsgs []*types.SignedSSVMessage) {
	for _, msg := range filterPartialSigs(ConvertBroadcastedMessagesToSSVMessages(broadcastedSignedMsgs)) {
		require.Equal(t, hex.EncodeToString(expected[:]), hex.EncodeToString(msg.MsgID[:]), "output message ID")
	}
}

// Compare partial sig output messages without assuming any order between messages (asynchonous)
func ComparePartialSignatureOutputMessagesInAsynchronousOrder(t *testing.T, expectedMessages []*types.PartialSignatureMessages, broadcastedSignedMsgs []*types.SignedSSVMessage, committee []*types.Operator) {

	require.NoError(t, VerifyListOfSignedSSVMessages(broadcastedSignedMsgs, committee))

	broadcastedMsgs := ConvertBroadcastedMessagesToSSVMessages(broadcastedSignedMsgs)
	broadcastedMsgs = filterPartialSigs(broadcastedMsgs)

	// Require that:
	// - the broadcasted and expected messages have equal length
	// - every broadcasted message is linked (equal) to an expected message
	// - two broadcasted messages are not linked to the same expected message
	// i.e. a bijection between the lists
	require.Len(t, broadcastedMsgs, len(expectedMessages))

	expectedMsgAlreadyLinked := make([]bool, len(expectedMessages))
	for i := range expectedMsgAlreadyLinked {
		expectedMsgAlreadyLinked[i] = false
	}
	for _, msg := range broadcastedMsgs {
		msg1 := &types.PartialSignatureMessages{}
		require.NoError(t, msg1.Decode(msg.Data))

		found := false
		for expectedMsgIndex, msg2 := range expectedMessages {
			if expectedMsgAlreadyLinked[expectedMsgIndex] {
				continue
			}
			err := ComparePartialSignatureMessages(msg1, msg2)
			if err == nil {
				found = true
				expectedMsgAlreadyLinked[expectedMsgIndex] = true
				break
			}
		}
		require.True(t, found)
	}

	// Assert that all expected messages are linked.
	// An expected message not linked should be an impossible state (i.e. an error should be triggered by the above checks)
	for _, linked := range expectedMsgAlreadyLinked {
		require.True(t, linked)
	}
}

func RootCountMapForPartialSignatureMessages(msg *types.PartialSignatureMessages) map[string]int {
	roots := make(map[string]int)

	for _, partialSigMessage := range msg.Messages {
		root, err := partialSigMessage.GetRoot()
		if err != nil {
			panic(err)
		}
		rootStr := hex.EncodeToString(root[:])
		if _, found := roots[rootStr]; !found {
			roots[rootStr] = 0
		}
		roots[rootStr] += 1
	}

	return roots
}

func ComparePartialSignatureMessages(msg1 *types.PartialSignatureMessages, msg2 *types.PartialSignatureMessages) error {

	if len(msg1.Messages) != len(msg2.Messages) {
		return errors.New("different messages length")
	}

	// messages are not guaranteed to be in order so we map their roots and then test all roots to match and have the same multiplicity
	roots1 := RootCountMapForPartialSignatureMessages(msg1)
	roots2 := RootCountMapForPartialSignatureMessages(msg2)

	// Compare roots and their multiplicity
	if len(roots1) != len(roots2) {
		return errors.New("messages have different sets of roots")
	}
	for r1, r1Count := range roots1 {
		foundSameRootAndSameCount := false
		for r2, r2Count := range roots2 {
			if r1 == r2 {
				foundSameRootAndSameCount = (r1Count == r2Count)
				break
			}
		}
		if !foundSameRootAndSameCount {
			return errors.New("missing output msg")
		}
	}

	// test that slot is correct in broadcasted msg
	if msg1.Slot != msg2.Slot {
		return errors.New("incorrect broadcasted slot")
	}
	// test that type is correct in broadcasted msg
	if msg1.Type != msg2.Type {
		return errors.New("incorrect broadcasted type")
	}
	return nil
}

func CompareSignedSSVMessageOutputMessages(t *testing.T, expectedMessages []*types.SignedSSVMessage, broadcastedSignedMsgs []*types.SignedSSVMessage, committee []*types.Operator) {

	require.NoError(t, VerifyListOfSignedSSVMessages(broadcastedSignedMsgs, committee))

	require.Len(t, broadcastedSignedMsgs, len(expectedMessages))

	for index, msg := range broadcastedSignedMsgs {
		r1, _ := msg.GetRoot()

		msg2 := expectedMessages[index]
		r2, _ := msg2.GetRoot()

		require.EqualValues(t, r1, r2, fmt.Sprintf("output msg %d roots not equal", index))
	}
}

func CompareBroadcastedBeaconMsgs(t *testing.T, expectedRoots []string, broadcastedRoots []phase0.Root) {
	require.Len(t, broadcastedRoots, len(expectedRoots))

	// broadcastedRootAlreadyLinked has to purpose of not using the same
	// broadcasted root twice when confirming that an expected root exists
	broadcastedRootAlreadyLinked := make([]bool, len(broadcastedRoots))
	for i := range broadcastedRootAlreadyLinked {
		broadcastedRootAlreadyLinked[i] = false
	}
	for _, r1 := range expectedRoots {
		found := false
		for index2, r2 := range broadcastedRoots {
			if broadcastedRootAlreadyLinked[index2] {
				continue
			}
			if r1 == hex.EncodeToString(r2[:]) {
				found = true
				broadcastedRootAlreadyLinked[index2] = true
				break
			}
		}
		require.Truef(t, found, "broadcasted beacon root not found")
	}
}

// CompareBroadcastedBeaconMsgsInOrder is CompareBroadcastedBeaconMsgs for a vector that pins submit order.
func CompareBroadcastedBeaconMsgsInOrder(t *testing.T, expectedRoots []string, broadcastedRoots []phase0.Root) {
	require.Len(t, broadcastedRoots, len(expectedRoots))
	for i, r := range expectedRoots {
		require.Equalf(t, r, hex.EncodeToString(broadcastedRoots[i][:]), "broadcasted beacon root %d out of order", i)
	}
}

func CompareConsensusData(t *testing.T, expectedData [][]byte, actualData [][]byte) {
	require.Len(t, actualData, len(expectedData))
	// expectedData should be compared to actualData in order
	for i := range expectedData {
		compareConsensusDataSample(t, expectedData[i], actualData[i])
	}
}

// compareConsensusDataSample compares two consensus data samples.
// It tries decoding into BeaconVote or ValidatorConsensusData
// and compare each type accordingly.
func compareConsensusDataSample(t *testing.T, expectedData []byte, actualData []byte) {
	expectedBeaconVote := &types.BeaconVote{}
	if err := expectedBeaconVote.Decode(expectedData); err == nil {
		actualBeaconVote := &types.BeaconVote{}
		require.NoError(t, actualBeaconVote.Decode(actualData))
		compareBeaconVotes(t, expectedBeaconVote, actualBeaconVote)
		return
	}

	expectedValidatorData := &types.ValidatorConsensusData{}
	if err := expectedValidatorData.Decode(expectedData); err == nil {
		actualValidatorData := &types.ValidatorConsensusData{}
		require.NoError(t, actualValidatorData.Decode(actualData))
		compareValidatorConsensusData(t, expectedValidatorData, actualValidatorData)
		return
	}

	require.Fail(t, "could not decode consensus data as any known type")
}

// Compare beacon votes
func compareBeaconVotes(t *testing.T, expectedVotes *types.BeaconVote, actualVotes *types.BeaconVote) {
	require.Equal(t, expectedVotes.BlockRoot, actualVotes.BlockRoot, "beacon vote block root mismatch")
	require.Equal(t, expectedVotes.Source.Epoch, actualVotes.Source.Epoch, "beacon vote source epoch mismatch")
	require.Equal(t, expectedVotes.Source.Root, actualVotes.Source.Root, "beacon vote source root mismatch")
	require.Equal(t, expectedVotes.Target.Epoch, actualVotes.Target.Epoch, "beacon vote target epoch mismatch")
	require.Equal(t, expectedVotes.Target.Root, actualVotes.Target.Root, "beacon vote target root mismatch")
	require.Equal(t, expectedVotes.AttestationDataIndex, actualVotes.AttestationDataIndex, "beacon vote attestation data index mismatch")
}

// Compare validator consensus data
func compareValidatorConsensusData(t *testing.T, expectedData *types.ValidatorConsensusData, actualData *types.ValidatorConsensusData) {
	require.Equal(t, expectedData.DataSSZ, actualData.DataSSZ, "validator consensus data mismatch")
	require.Equal(t, expectedData.Version, actualData.Version, "validator consensus data version mismatch")
	compareValidatorDuty(t, &expectedData.Duty, &actualData.Duty)
}

// Compare duty
func compareValidatorDuty(t *testing.T, expectedDuty *types.ValidatorDuty, actualDuty *types.ValidatorDuty) {
	require.Equal(t, expectedDuty.Type, actualDuty.Type, "validator duty type mismatch")
	require.Equal(t, expectedDuty.PubKey, actualDuty.PubKey, "validator duty pubkey mismatch")
	require.Equal(t, expectedDuty.Slot, actualDuty.Slot, "validator duty slot mismatch")
	require.Equal(t, expectedDuty.ValidatorIndex, actualDuty.ValidatorIndex, "validator duty validator index mismatch")
	require.Equal(t, expectedDuty.CommitteeIndex, actualDuty.CommitteeIndex, "validator duty committee index mismatch")
	require.Equal(t, expectedDuty.CommitteeLength, actualDuty.CommitteeLength, "validator duty committee length mismatch")
	require.Equal(t, expectedDuty.CommitteesAtSlot, actualDuty.CommitteesAtSlot, "validator duty committees at slot mismatch")
	require.Equal(t, expectedDuty.ValidatorCommitteeIndex, actualDuty.ValidatorCommitteeIndex, "validator duty validator committee index mismatch")
	require.Equal(t, expectedDuty.ValidatorSyncCommitteeIndices, actualDuty.ValidatorSyncCommitteeIndices, "validator duty validator sync committee indices mismatch")
}
