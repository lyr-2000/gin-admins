package logins

import "testing"

func Test_verifySignedToken(t *testing.T) {
	token := generateSignedToken("test", "secret")
	if !verifySignedToken(token, "secret") {
		t.Errorf("verifySignedToken() = %v, want %v", token, "secret")
	}
}
