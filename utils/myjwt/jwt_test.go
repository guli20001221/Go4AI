package myjwt

import "testing"

func TestParseTokenRejectsInvalidToken(t *testing.T) {
	username, ok := ParseToken("not-a-valid-token")
	if ok {
		t.Fatalf("expected invalid token to be rejected, got username %q", username)
	}
	if username != "" {
		t.Fatalf("expected empty username for invalid token, got %q", username)
	}
}
