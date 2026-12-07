package vm

import (
	"fmt"
	"strings"

	"github.com/glade-sh/glade/internal/apexversion"
)

// cryptoKeyServiceUnavailableMessage is the SecurityException text the API 68
// capture (apextest testdata/conformance/api68_native crypto-ec, crypto-jwe)
// records for the EC key and JWE methods in a Developer scratch org created
// without the PlatformEncryption feature, at source APIs 67.0 and 68.0.
const cryptoKeyServiceUnavailableMessage = "This crypto method is not available. Contact your Salesforce administrator."

// cryptoKeyServiceGate rejects the captured EC key and JWE calls before any
// argument validation: an invalid algorithm alias, a truncated key blob and a
// three-part token all fail with the same text. Orgs that declare the
// PlatformEncryption feature run the key and JWE surface in crypto_ec_jwe.go.
// cryptoEncryptionEnabled reports the PlatformEncryption scratch feature.
func (vm *VM) cryptoEncryptionEnabled() bool {
	return vm.Org != nil && vm.Org.HasFeature("PlatformEncryption")
}

func (vm *VM) cryptoKeyServiceGate(callee string, args []Value) (Value, error) {
	if !vm.cryptoEncryptionEnabled() {
		if callee == "Crypto.parseJwe" {
			if err := vm.jwePartCountBeforeGate(args); err != nil {
				return Null, err
			}
		}
		return Null, newExceptionError("System.SecurityException", cryptoKeyServiceUnavailableMessage)
	}
	switch callee {
	case "Crypto.generateKeyPair":
		return vm.cryptoGenerateKeyPair(args)
	case "Crypto.getPrivateKey", "Crypto.getPublicKey":
		return vm.cryptoGetKeyPart(callee, args)
	case "Crypto.parseJwe":
		return vm.cryptoParseJwe(args)
	case "Crypto.encrypt":
		return vm.cryptoJweEncrypt(args)
	case "Crypto.decrypt":
		return vm.cryptoJweDecrypt(args)
	}
	return Null, unsupportedCallError(callee + " local key, certificate, encryption, and random surfaces")
}

// jwePartCountBeforeGate is the part count check a saved @IsTest method
// reaches before the closed key-service gate. The version grid ran
// "eyJhbGciOiJFTE0xMjgifQ.e30." in a Developer scratch org without features
// at APIs 50.0 through 68.0, and every row counted two parts: trailing empty
// parts are dropped. Anonymous parseJwe captures record the gate, and inputs
// over the size limit, with five parts, or with no nonempty part were not
// captured here, so they keep the gate.
func (vm *VM) jwePartCountBeforeGate(args []Value) error {
	if vm.testContext == nil || vm.testContext.Draining || vm.currentMethod.ClassName == "" ||
		vm.currentTrigger || vm.currentAsyncKind != "" ||
		!(apexversion.Range{Since: 50, Until: 69}).Allows(vm.currentMethod.APIVersion) || len(args) != 1 {
		return nil
	}
	compact, ok := cryptoBlobBytes(args[0])
	if !ok || len(compact) > jweMaxTokenBytes {
		return nil
	}
	parts := strings.Split(string(compact), ".")
	for len(parts) > 0 && parts[len(parts)-1] == "" {
		parts = parts[:len(parts)-1]
	}
	if len(parts) == 0 || len(parts) == 5 {
		return nil
	}
	return newExceptionError("System.SecurityException", fmt.Sprintf("Invalid JWE compact serialization. Expected 5 dot-separated parts, got %d", len(parts)))
}

// System.JweToken is a value container: the 8-argument constructor stores the
// components and the getters return them (api68_native JWE-CONTAINER-67/68).
const jweTokenType = "System.JweToken"

var jweTokenFields = []string{"algorithm", "encryptionAlgorithm", "ephemeralPublicKey", "encryptedKey", "iv", "ciphertext", "tag", "aad"}

func isJweTokenType(typeName string) bool {
	return strings.EqualFold(typeName, jweTokenType) || strings.EqualFold(typeName, "JweToken")
}

func constructJweToken(args []Value, namedArgs map[string]Value) (Value, error) {
	if len(namedArgs) != 0 || len(args) != len(jweTokenFields) {
		return Null, fmt.Errorf("System.JweToken constructor expects algorithm, encryption algorithm and six Blob components")
	}
	token := Object(jweTokenType)
	for i, field := range jweTokenFields {
		arg := args[i]
		// The capture covers String algorithms and non-null Blobs only.
		if i < 2 && arg.Kind != ValueString || i >= 2 && (arg.Kind != ValueObject || arg.Type != "Blob") {
			return Null, unsupportedCallError("System.JweToken constructor with null or non-Blob components")
		}
		token.Fields[field] = arg
	}
	return token, nil
}

func callJweTokenMember(receiver Value, method string, args []Value) (Value, bool, error) {
	if len(args) != 0 {
		return Null, false, nil
	}
	switch strings.ToLower(method) {
	case "getalgorithm":
		return receiver.Fields["algorithm"], true, nil
	case "getencryptionalgorithm":
		return receiver.Fields["encryptionAlgorithm"], true, nil
	case "getephemeralpublickey":
		return receiver.Fields["ephemeralPublicKey"], true, nil
	case "getencryptedkey":
		return receiver.Fields["encryptedKey"], true, nil
	case "getiv":
		return receiver.Fields["iv"], true, nil
	case "getciphertext":
		return receiver.Fields["ciphertext"], true, nil
	case "gettag":
		return receiver.Fields["tag"], true, nil
	case "getaad":
		return receiver.Fields["aad"], true, nil
	case "tostring":
		return String(jweTokenString(receiver)), true, nil
	}
	return Null, false, nil
}

// jweTokenString renders the captured toString shape: algorithm names and the
// byte length of each Blob component.
func jweTokenString(token Value) string {
	length := func(field string) int {
		return len(token.Fields[field].Fields["value"].String())
	}
	return fmt.Sprintf("System.JweToken[alg=%s, enc=%s, epkLen=%d, encKeyLen=%d, ivLen=%d, ciphertextLen=%d, tagLen=%d, aadLen=%d]",
		token.Fields["algorithm"].Text, token.Fields["encryptionAlgorithm"].Text,
		length("ephemeralPublicKey"), length("encryptedKey"), length("iv"), length("ciphertext"), length("tag"), length("aad"))
}
