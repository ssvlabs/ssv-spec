package testingutils

import (
	"crypto/rsa"

	"github.com/ssvlabs/ssv-spec/qbft"
	"github.com/ssvlabs/ssv-spec/types"
)

// TestingOtherIdentifier is an instance identifier that differs from TestingIdentifier only in its last byte
var TestingOtherIdentifier = func() []byte {
	identifier := [56]byte{1, 2, 3, 4}
	identifier[55] = 1
	return identifier[:]
}()

// WithMsgID returns msg with its SSV message MsgID set to msgID, signed again by every signer of ids. The QBFT
// message and FullData are unchanged.
func WithMsgID(sks []*rsa.PrivateKey, ids []types.OperatorID, msg *types.SignedSSVMessage, msgID []byte) *types.SignedSSVMessage {
	ssvMsg := *msg.SSVMessage
	copy(ssvMsg.MsgID[:], msgID)
	return resign(sks, ids, msg, &ssvMsg)
}

// WithQBFTIdentifier returns msg with its QBFT message Identifier set to identifier, signed again by id. The SSV
// message MsgID and FullData are unchanged.
func WithQBFTIdentifier(sk *rsa.PrivateKey, id types.OperatorID, msg *types.SignedSSVMessage, identifier []byte) *types.SignedSSVMessage {
	qbftMsg, err := qbft.DecodeMessage(msg.SSVMessage.Data)
	if err != nil {
		panic(err)
	}
	qbftMsg.Identifier = identifier
	ssvMsg := *msg.SSVMessage
	ssvMsg.Data, err = qbftMsg.Encode()
	if err != nil {
		panic(err)
	}
	return resign([]*rsa.PrivateKey{sk}, []types.OperatorID{id}, msg, &ssvMsg)
}

func resign(sks []*rsa.PrivateKey, ids []types.OperatorID, msg *types.SignedSSVMessage, ssvMsg *types.SSVMessage) *types.SignedSSVMessage {
	ret := &types.SignedSSVMessage{SSVMessage: ssvMsg, FullData: msg.FullData}
	for i, sk := range sks {
		signed := SignedSSVMessageWithSigner(ids[i], sk, ssvMsg)
		ret.OperatorIDs = append(ret.OperatorIDs, ids[i])
		ret.Signatures = append(ret.Signatures, signed.Signatures[0])
	}
	return ret
}
