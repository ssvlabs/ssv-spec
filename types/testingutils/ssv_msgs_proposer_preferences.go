package testingutils

import (
	"github.com/attestantio/go-eth2-client/spec/phase0"
	"github.com/herumi/bls-eth-go-binary/bls"

	"github.com/ssvlabs/ssv-spec/types"
	"github.com/ssvlabs/ssv-spec/types/gloas"
)

// ==================================================
// SSVMessage
// ==================================================

var SSVMsgProposerPreferences = func(qbftMsg *types.SignedSSVMessage, partialSigMsg *types.PartialSignatureMessages) *types.SSVMessage {
	return ssvMsg(qbftMsg, partialSigMsg, types.NewValidatorMsgID(TestingSSVDomainType, types.ValidatorPK(TestingValidatorPubKey), types.RoleProposerPreferences))
}

// ==================================================
// PreConsensus
// ==================================================

var PreConsensusProposerPreferencesMsg = func(msgSK *bls.SecretKey, msgID types.OperatorID) *types.PartialSignatureMessages {
	return proposerPreferencesMsg(msgSK, msgID, 1, false, TestingDutySlotGloas, false)
}

// PreConsensusProposerPreferencesGasLimitMsg is an operator's partial for a proposal slot's preference with the
// given target gas limit.
var PreConsensusProposerPreferencesGasLimitMsg = func(msgSK *bls.SecretKey, msgID types.OperatorID, proposalSlot phase0.Slot, targetGasLimit uint64) *types.PartialSignatureMessages {
	return proposerPreferencesMsgFor(msgSK, msgID, 1, TestingProposerPreferencesWithGasLimit(proposalSlot, targetGasLimit), false)
}

// PreConsensusProposerPreferencesMsgForSlot is an operator's preference partial for a proposal slot.
var PreConsensusProposerPreferencesMsgForSlot = func(msgSK *bls.SecretKey, msgID types.OperatorID, proposalSlot phase0.Slot) *types.PartialSignatureMessages {
	return proposerPreferencesMsg(msgSK, msgID, 1, false, proposalSlot, false)
}

var PreConsensusProposerPreferencesTooFewRootsMsg = func(msgSK *bls.SecretKey, msgID types.OperatorID) *types.PartialSignatureMessages {
	return proposerPreferencesMsg(msgSK, msgID, 0, false, TestingDutySlotGloas, false)
}

var PreConsensusProposerPreferencesTooManyRootsMsg = func(msgSK *bls.SecretKey, msgID types.OperatorID) *types.PartialSignatureMessages {
	return proposerPreferencesMsg(msgSK, msgID, 2, false, TestingDutySlotGloas, false)
}

var PreConsensusProposerPreferencesWrongBeaconSigMsg = func(msgSK *bls.SecretKey, msgID types.OperatorID) *types.PartialSignatureMessages {
	return proposerPreferencesMsg(msgSK, msgID, 1, false, TestingDutySlotGloas, true)
}

var PreConsensusProposerPreferencesNextEpochMsg = func(msgSK *bls.SecretKey, msgID types.OperatorID) *types.PartialSignatureMessages {
	return proposerPreferencesMsg(msgSK, msgID, 1, false, TestingDutySlotGloasNextEpoch, false)
}

// PreConsensusProposerPreferencesSecondSlotMsg targets the second concurrently-active lookahead
// proposal slot (TestingProposerPreferencesSecondDuty).
var PreConsensusProposerPreferencesSecondSlotMsg = func(msgSK *bls.SecretKey, msgID types.OperatorID) *types.PartialSignatureMessages {
	return proposerPreferencesMsg(msgSK, msgID, 1, false, TestingDutySlotGloas+1, false)
}

// PreConsensusProposerPreferencesWrongRootMsg carries a preference derived from a diverging
// dependent root: a valid message from a peer whose beacon node observed a different duty
// assignment, so it must fail the operator's expected-root check rather than mix into a quorum.
var PreConsensusProposerPreferencesWrongRootMsg = func(msgSK *bls.SecretKey, msgID types.OperatorID) *types.PartialSignatureMessages {
	return proposerPreferencesMsg(msgSK, msgID, 1, true, TestingDutySlotGloas, false)
}

// ==================================================
// Builder Request Auth (SIP #94 §5)
// ==================================================

// PreConsensusBuilderRequestAuthMsg is one operator's RequestAuthPartialSig container: a partial signature
// per configured entry data, all riding one message (the multi-root pre-consensus shape).
var PreConsensusBuilderRequestAuthMsg = func(msgSK *bls.SecretKey, msgID types.OperatorID, dataList [][]byte) *types.PartialSignatureMessages {
	return builderRequestAuthMsg(msgSK, msgID, dataList, TestingDutySlotGloas)
}

// PreConsensusBuilderRequestAuthMsgForSlot is PreConsensusBuilderRequestAuthMsg for a proposal slot.
var PreConsensusBuilderRequestAuthMsgForSlot = func(msgSK *bls.SecretKey, msgID types.OperatorID, dataList [][]byte, proposalSlot phase0.Slot) *types.PartialSignatureMessages {
	return builderRequestAuthMsg(msgSK, msgID, dataList, proposalSlot)
}

// PreConsensusBuilderRequestAuthWrongRootMsg carries a container with one matching entry and one partial
// for a divergent (non-frozen) auth data — a valid message from a peer whose configured entries disagree.
// The receiver keeps the matching entry and ignores the divergent one (SIP #94 §5/§7 per-builder
// isolation), so the divergence costs that builder, not the whole packet.
var PreConsensusBuilderRequestAuthWrongRootMsg = func(msgSK *bls.SecretKey, msgID types.OperatorID, matchingData []byte) *types.PartialSignatureMessages {
	return builderRequestAuthMsg(msgSK, msgID, [][]byte{matchingData, []byte("divergent-builder-auth-data")}, TestingDutySlotGloas)
}

// PreConsensusBuilderRequestAuthBadFirstShareMsg signs the first entry's root with the wrong validator key
// (a structurally valid partial that fails beacon-sig verification) and the rest correctly — one packet
// whose first auth root cannot reconstruct while the others can. It pins per-root isolation on the
// reconstruction/submit side: a bad share for one root must not strand the others (SIP #94 §5).
var PreConsensusBuilderRequestAuthBadFirstShareMsg = func(msgSK *bls.SecretKey, msgID types.OperatorID, dataList [][]byte) *types.PartialSignatureMessages {
	return builderRequestAuthMsgBadShareAt(msgSK, msgID, dataList, TestingDutySlotGloas, 0)
}

var builderRequestAuthMsg = func(
	sk *bls.SecretKey,
	id types.OperatorID,
	dataList [][]byte,
	proposalSlot phase0.Slot,
) *types.PartialSignatureMessages {
	return builderRequestAuthMsgBadShareAt(sk, id, dataList, proposalSlot, -1)
}

// builderRequestAuthMsgBadShareAt builds one operator's RequestAuthPartialSig container, signing every entry
// with the operator's own key except the one at badShareAt (if in range), which is signed with a different
// validator key so its partial fails beacon-signature verification while keeping the correct signing root.
var builderRequestAuthMsgBadShareAt = func(
	sk *bls.SecretKey,
	id types.OperatorID,
	dataList [][]byte,
	proposalSlot phase0.Slot,
	badShareAt int,
) *types.PartialSignatureMessages {
	signer := NewTestingKeyManager()
	beacon := NewTestingBeaconNode()
	epoch := types.BeaconTestNetwork.EstimatedEpochAtSlot(proposalSlot)
	d, _ := beacon.DomainData(epoch, types.DomainBuilderRequestAuth)

	msgs := &types.PartialSignatureMessages{
		Type:     types.RequestAuthPartialSig,
		Slot:     proposalSlot,
		Messages: []*types.PartialSignatureMessage{},
	}
	for i, data := range dataList {
		auth := TestingBuilderRequestAuth(data, proposalSlot)
		signed, root, _ := signer.SignBeaconObject(auth, d, sk.GetPublicKey().Serialize(), types.DomainBuilderRequestAuth)
		if i == badShareAt {
			// Same signing root, but signed by a different validator key so the partial fails verification.
			signed, root, _ = signer.SignBeaconObject(auth, d, Testing7SharesSet().ValidatorPK.Serialize(), types.DomainBuilderRequestAuth)
		}
		msgs.Messages = append(msgs.Messages, &types.PartialSignatureMessage{
			PartialSignature: signed[:],
			SigningRoot:      root,
			Signer:           id,
			ValidatorIndex:   TestingValidatorIndex,
		})
	}
	return msgs
}

var proposerPreferencesMsg = func(
	sk *bls.SecretKey,
	id types.OperatorID,
	msgCnt int,
	divergingDependentRoot bool,
	proposalSlot phase0.Slot,
	wrongBeaconSig bool,
) *types.PartialSignatureMessages {
	preferences := TestingProposerPreferences(proposalSlot)
	if divergingDependentRoot {
		preferences.DependentRoot = TestingBlockRoot
	}
	return proposerPreferencesMsgFor(sk, id, msgCnt, preferences, wrongBeaconSig)
}

// proposerPreferencesMsgFor is an operator's packet of msgCnt partials over preferences.
var proposerPreferencesMsgFor = func(
	sk *bls.SecretKey,
	id types.OperatorID,
	msgCnt int,
	preferences *gloas.ProposerPreferences,
	wrongBeaconSig bool,
) *types.PartialSignatureMessages {
	signer := NewTestingKeyManager()
	beacon := NewTestingBeaconNode()
	epoch := types.BeaconTestNetwork.EstimatedEpochAtSlot(preferences.ProposalSlot)
	d, _ := beacon.DomainData(epoch, types.DomainProposerPreferences)

	signed, root, _ := signer.SignBeaconObject(preferences, d, sk.GetPublicKey().Serialize(), types.DomainProposerPreferences)
	if wrongBeaconSig {
		signed, root, _ = signer.SignBeaconObject(preferences, d, Testing7SharesSet().ValidatorPK.Serialize(), types.DomainProposerPreferences)
	}

	msgs := types.PartialSignatureMessages{
		Type:     types.ProposerPreferencesPartialSig,
		Slot:     preferences.ProposalSlot,
		Messages: []*types.PartialSignatureMessage{},
	}
	for i := 0; i < msgCnt; i++ {
		msg := &types.PartialSignatureMessage{
			PartialSignature: signed[:],
			SigningRoot:      root,
			Signer:           id,
			ValidatorIndex:   TestingValidatorIndex,
		}
		msgs.Messages = append(msgs.Messages, msg)
	}
	return &msgs
}
