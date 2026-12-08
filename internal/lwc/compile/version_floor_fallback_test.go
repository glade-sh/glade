package compile

import "testing"

func TestSourceVersion58NativeAdmission(t *testing.T) {
	if version, err := resolveLWCSourceAPIVersion("58.0"); err != nil || version != 58 {
		t.Fatalf("API 58.0: got %d, %v", version, err)
	}
}
