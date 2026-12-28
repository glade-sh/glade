package dwgo

import (
	"crypto/hmac"
	"crypto/md5"
	"crypto/sha1"
	"crypto/sha256"
	"crypto/sha3"
	"crypto/sha512"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"fmt"
	"hash"
	"strconv"
	"strings"
	"unicode/utf8"
)

// dw::core::URL and dw::Crypto answer as Salesforce does (captured rows in
// testdata/url_crypto). An argument or algorithm that was not settled there is
// a gap, never a guess.
const (
	urlModule    = "dw::core::URL"
	cryptoModule = "dw::Crypto"
)

func init() {
	projectBuiltinRegistry[urlModule] = map[string]builtinSpec{
		"compose":            {2, 2, composeURI},
		"parseURI":           {1, 1, parseURI},
		"encodeURI":          {1, 1, urlEncoder("encodeURI", "!#$&'()*,-./:;=?@_~")},
		"encodeURIComponent": {1, 1, urlEncoder("encodeURIComponent", "!'()*-._~")},
		"decodeURI":          {1, 1, urlDecoder("decodeURI")},
		"decodeURIComponent": {1, 1, urlDecoder("decodeURIComponent")},
	}
	projectBuiltinRegistry[cryptoModule] = map[string]builtinSpec{
		"MD5":        {1, 1, cryptoHex("MD5", md5.New)},
		"SHA1":       {1, 1, cryptoHex("SHA1", sha1.New)},
		"hashWith":   {1, 2, cryptoHashWith},
		"HMACBinary": {2, 3, cryptoHMACBinary},
		"HMACWith":   {3, 3, cryptoHMACWith},
	}
}

func urlText(name string, v value) (string, error) {
	switch v.kind {
	case "string":
		if len(v.text) > evalMaxBytes/12 {
			return "", evalOutputLimit()
		}
		return v.text, nil
	case "boolean":
		return strconv.FormatBool(v.flag), nil
	case "number", "decimal", "integer", "long":
		if _, err := strconv.ParseInt(v.text, 10, 64); err == nil {
			return v.text, nil
		}
	case "null":
		return "", fmt.Errorf("%s expects a String", name)
	}
	return "", gapf("%s of a %s value", name, v.kind)
}

func urlEncoder(name, safe string) func([]value) (value, error) {
	return func(args []value) (value, error) {
		text, err := urlText(name, args[0])
		if err != nil {
			return value{}, err
		}
		var out strings.Builder
		for _, r := range text {
			switch {
			case r < utf8.RuneSelf && (r >= 'a' && r <= 'z' || r >= 'A' && r <= 'Z' || r >= '0' && r <= '9' || strings.ContainsRune(safe, r)):
				out.WriteRune(r)
			case r > 0xFFFF:
				// Salesforce encodes each half of a surrogate pair as "?".
				out.WriteString("%3F%3F")
			default:
				for _, b := range []byte(string(r)) {
					fmt.Fprintf(&out, "%%%02X", b)
				}
			}
		}
		return evalText(out.String()), nil
	}
}

// Both decoders read form encoding: "+" is a space and every escape is decoded.
func urlDecoder(name string) func([]value) (value, error) {
	return func(args []value) (value, error) {
		text, err := urlText(name, args[0])
		if err != nil {
			return value{}, err
		}
		raw := make([]byte, 0, len(text))
		for i := 0; i < len(text); i++ {
			switch text[i] {
			case '+':
				raw = append(raw, ' ')
			case '%':
				if i+3 > len(text) {
					return value{}, fmt.Errorf("%s: incomplete escape", name)
				}
				b, err := hex.DecodeString(text[i+1 : i+3])
				if err != nil {
					return value{}, fmt.Errorf("%s: invalid escape", name)
				}
				raw = append(raw, b[0])
				i += 2
			default:
				raw = append(raw, text[i])
			}
		}
		decoded, err := decodeReplacing(raw)
		if err != nil {
			return value{}, err
		}
		return evalText(decoded), nil
	}
}

// decodeReplacing reads UTF-8 as Java does: one U+FFFD for each longest
// prefix of a sequence that cannot be completed, and one for an encoded
// surrogate.
func decodeReplacing(raw []byte) (string, error) {
	var out strings.Builder
	continuation := func(i int, low, high byte) bool { return i < len(raw) && raw[i] >= low && raw[i] <= high }
	for i := 0; i < len(raw); {
		r, size := utf8.DecodeRune(raw[i:])
		if r != utf8.RuneError || size > 1 {
			out.WriteRune(r)
			i += size
			continue
		}
		lead, n := raw[i], 1
		low, high := byte(0x80), byte(0xBF)
		switch {
		case lead == 0xED && continuation(i+1, 0xA0, 0xBF):
			if !continuation(i+2, 0x80, 0xBF) {
				return "", gapf("decoding an incomplete surrogate")
			}
			n = 3
		case lead >= 0xE0 && lead <= 0xF4:
			if lead == 0xE0 {
				low = 0xA0
			}
			if lead == 0xF0 {
				low = 0x90
			}
			if lead == 0xF4 {
				high = 0x8F
			}
			if continuation(i+1, low, high) {
				n = 2
				if lead >= 0xF0 && continuation(i+2, 0x80, 0xBF) {
					n = 3
				}
			}
		}
		out.WriteRune(utf8.RuneError)
		i += n
	}
	return out.String(), nil
}

// cryptoBytes reads a Binary argument. A String converts to its UTF-8 bytes.
func cryptoBytes(name string, v value) ([]byte, error) {
	switch v.kind {
	case "blob":
		return base64.StdEncoding.DecodeString(v.text)
	case "string":
		return []byte(v.text), nil
	case "null", "boolean":
		return nil, fmt.Errorf("%s expects a Binary value", name)
	}
	return nil, gapf("%s of a %s value", name, v.kind)
}

func cryptoHex(name string, newHash func() hash.Hash) func([]value) (value, error) {
	return func(args []value) (value, error) {
		data, err := cryptoBytes(name, args[0])
		if err != nil {
			return value{}, err
		}
		h := newHash()
		h.Write(data)
		return evalText(hex.EncodeToString(h.Sum(nil))), nil
	}
}

var cryptoDigests = map[string]func() hash.Hash{
	"md2": newMD2, "md5": md5.New, "sha": sha1.New, "sha1": sha1.New, "sha-1": sha1.New,
	"sha-224": sha256.New224, "sha-256": sha256.New, "sha256": sha256.New,
	"sha-384": sha512.New384, "sha-512": sha512.New,
	"sha-512/224": sha512.New512_224, "sha-512/256": sha512.New512_256,
	"sha3-256": func() hash.Hash { return sha3.New256() },
	"sha3-512": func() hash.Hash { return sha3.New512() },
}

func cryptoHashWith(args []value) (value, error) {
	data, err := cryptoBytes("hashWith", args[0])
	if err != nil {
		return value{}, err
	}
	algorithm := "SHA-1"
	if len(args) == 2 {
		if args[1].kind != "string" {
			return value{}, gapf("hashWith algorithm that is not a String")
		}
		algorithm = args[1].text
	}
	newHash, ok := cryptoDigests[strings.ToLower(algorithm)]
	if !ok && algorithm == "none" {
		return value{}, fmt.Errorf("Algorithm %s not available", algorithm)
	}
	if !ok {
		return value{}, gapf("hashWith algorithm %s", algorithm)
	}
	h := newHash()
	h.Write(data)
	return value{kind: "blob", text: base64.StdEncoding.EncodeToString(h.Sum(nil))}, nil
}

var cryptoMACs = map[string]func() hash.Hash{
	"hmacmd5": md5.New, "hmacsha1": sha1.New, "hmacsha224": sha256.New224,
	"hmacsha256": sha256.New, "hmacsha384": sha512.New384, "hmacsha512": sha512.New,
}

func cryptoMAC(name string, args []value) ([]byte, error) {
	key, err := cryptoBytes(name, args[0])
	if err != nil {
		return nil, err
	}
	data, err := cryptoBytes(name, args[1])
	if err != nil {
		return nil, err
	}
	algorithm := "HmacSHA1"
	if len(args) == 3 {
		if args[2].kind != "string" {
			return nil, gapf("%s algorithm that is not a String", name)
		}
		algorithm = args[2].text
	}
	newHash, ok := cryptoMACs[strings.ToLower(algorithm)]
	if !ok {
		// Salesforce rejects a digest name and an unknown name here.
		if _, digest := cryptoDigests[strings.ToLower(algorithm)]; digest || algorithm == "none" {
			return nil, fmt.Errorf("Algorithm %s not available", algorithm)
		}
		return nil, gapf("%s algorithm %s", name, algorithm)
	}
	if len(key) == 0 {
		return nil, errors.New("Empty key")
	}
	mac := hmac.New(newHash, key)
	mac.Write(data)
	return mac.Sum(nil), nil
}

func cryptoHMACBinary(args []value) (value, error) {
	sum, err := cryptoMAC("HMACBinary", args)
	if err != nil {
		return value{}, err
	}
	return value{kind: "blob", text: base64.StdEncoding.EncodeToString(sum)}, nil
}

func cryptoHMACWith(args []value) (value, error) {
	sum, err := cryptoMAC("HMACWith", args)
	if err != nil {
		return value{}, err
	}
	return evalText(hex.EncodeToString(sum)), nil
}
