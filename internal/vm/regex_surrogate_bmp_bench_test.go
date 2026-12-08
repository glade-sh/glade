package vm

import (
	"strings"
	"testing"
)

// Ordinary BMP regex inputs that hold Hangul (UTF-8 lead byte ED) but no
// surrogate must not pay for the surrogate paths.
func benchmarkBMPApex(b *testing.B, source string) {
	program, err := CompileAnonymousWithOptions(source, CompileOptions{APIVersion: "62.0"})
	if err != nil {
		b.Fatal(err)
	}
	b.ReportAllocs()
	b.ResetTimer()
	for i := 0; i < b.N; i++ {
		if _, err := New(nil).Execute(program); err != nil {
			b.Fatal(err)
		}
	}
}

func BenchmarkRegexBMPLookingAtRegion(b *testing.B) {
	benchmarkBMPApex(b, "String s = '"+strings.Repeat("한", 4096)+"X'; Matcher m = Pattern.compile('.*X').matcher(s).region(4095, 4096); m.useTransparentBounds(true); Boolean r = m.lookingAt();")
}

func BenchmarkRegexBMPReplaceAll(b *testing.B) {
	benchmarkBMPApex(b, "String s = '"+strings.Repeat("한", 4096)+"'; String r = s.replaceAll('Z', '!');")
}

// Long ASCII strings (no ED byte) must keep the SIMD skip in hasLoneSurrogate.
func BenchmarkJSONSerializeASCII(b *testing.B) {
	benchmarkBMPApex(b, "String s = '"+strings.Repeat(`<\"abcdefgh\" x `, 4096)+"'; List<String> l = new List<String>{s,s,s,s}; String r = JSON.serialize(l);")
}
