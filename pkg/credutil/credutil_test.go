package credutil

import (
	"strings"
	"testing"
)

func TestSafePasswordCharsetExcludesProblemChars(t *testing.T) {
	for _, ch := range safePasswordCharset {
		if strings.ContainsRune("@#$%&*\\/:;'\"`", ch) {
			t.Fatalf("unsafe password charset contains config-problem character %q", ch)
		}
	}
}

func TestGenPasswordAvoidsUnsafeCharacters(t *testing.T) {
	for i := 0; i < 200; i++ {
		password := GenPassword(20)
		for _, ch := range password {
			if strings.ContainsRune("@#$%&*\\/:;'\"`", ch) {
				t.Fatalf("generated password contains unsafe character %q: %q", ch, password)
			}
		}
	}
}

func TestGenPasswordIsUniqueAcrossCalls(t *testing.T) {
	seen := map[string]bool{}
	for i := 0; i < 50; i++ {
		password := GenPassword(20)
		if seen[password] {
			t.Fatalf("generated duplicate password %q", password)
		}
		seen[password] = true
	}
}

func TestRenderCredentialsPasswordWarning(t *testing.T) {
	noSecret := RenderCredentials("Milvus Vector DB", []Credential{
		{Label: "gRPC & RESTful API Endpoint", Value: "localhost:19530"},
		{Label: "Metrics & Health Endpoint", Value: "http://localhost:9091/healthz"},
	})
	if strings.Contains(noSecret, "此密码不会再次显示") {
		t.Fatalf("unexpected password warning when no secret credential is present")
	}

	withSecret := RenderCredentials("Milvus Vector DB", []Credential{
		{Label: "gRPC & RESTful API Endpoint", Value: "localhost:19530"},
		{Label: "Default Password", Value: "Milvus"},
	})
	if !strings.Contains(withSecret, "此密码不会再次显示") {
		t.Fatalf("expected password warning when secret credential is present")
	}
}
