package signedbeaconblock

import (
	"encoding/hex"

	"github.com/ssvlabs/ssv-spec/types/gloas"
	"github.com/ssvlabs/ssv-spec/types/spectest/testdoc"
	"github.com/ssvlabs/ssv-spec/types/testingutils"
)

// SignedBeaconBlockEncoding tests encoding and decoding a SignedBeaconBlock object.
func SignedBeaconBlockEncoding() *EncodingTest {
	byts, err := testingutils.TestSignedBeaconBlock.MarshalSSZ()
	if err != nil {
		panic(err.Error())
	}
	root, err := testingutils.TestSignedBeaconBlock.HashTreeRoot()
	if err != nil {
		panic(err.Error())
	}

	return NewEncodingTest(
		"signed beacon block encoding",
		testdoc.SignedBeaconBlockEncodingTestDoc,
		byts,
		root,
	)
}

// SignedBeaconBlockDevnet6Encoding tests encoding and decoding a real Gloas SignedBeaconBlock captured from lighthouse v8.2.0
// (glamsterdam-devnet-6): the codec must byte-round-trip a real CL's wire format (SIP #94 §4).
func SignedBeaconBlockDevnet6Encoding() *EncodingTest {
	decoded := &gloas.SignedBeaconBlock{}
	if err := decoded.UnmarshalSSZ(gloas.TestingDevnet6SignedBeaconBlockSSZ); err != nil {
		panic(err.Error())
	}
	root, err := decoded.HashTreeRoot()
	if err != nil {
		panic(err.Error())
	}

	return NewEncodingTest(
		"signed beacon block devnet-6 encoding",
		testdoc.SignedBeaconBlockDevnet6EncodingTestDoc,
		gloas.TestingDevnet6SignedBeaconBlockSSZ,
		root,
	)
}

// SignedBeaconBlockDevnet8ChainRoot tests a real Gloas SignedBeaconBlock from glamsterdam-devnet-8 (slot 144352)
// against a fixed root that rests on the chain's own block root (SIP #94 §4). Beyond the devnet-6 block it has a
// second payload attestation and an external bid, with five blob KZG commitments.
//
// The chain publishes the root of the block, gloas.TestingDevnet8BeaconBlockRoot, and not of the signed block, so
// the expected root is derived from it by SHA-256 alone: the hash of the block root followed by the signature's
// root, which is that of its 96 bytes as four 32-byte chunks, the last one zero. This repository's codec did not
// compute it, unlike the expected roots of the two vectors above (gloas.TestBeaconBlockRootMatchesChain repeats
// the derivation).
func SignedBeaconBlockDevnet8ChainRoot() *EncodingTest {
	root, err := hex.DecodeString("90209641f198d6cc4c2f18df809a38ea313bbd39e3c38eae79e88c92f71e457f")
	if err != nil {
		panic(err.Error())
	}

	return NewEncodingTest(
		"signed beacon block devnet-8 chain root",
		testdoc.SignedBeaconBlockDevnet8ChainRootTestDoc,
		gloas.TestingDevnet8SignedBeaconBlockSSZ,
		[32]byte(root),
	)
}
