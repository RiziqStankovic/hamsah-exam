package identity

import (
	"testing"
	"time"
)

func TestAccessTokenRoundTrip(t *testing.T) {
	manager := NewTokenManager("a-secret-long-enough-for-testing-only", 15*time.Minute, 24*time.Hour)
	user := User{ID: "7829ef35-8801-4ee4-8807-0ba03717d442", Role: RoleTeacher}
	raw, err := manager.Access(user, "session-1", time.Now().UTC())
	if err != nil {
		t.Fatal(err)
	}
	claims, err := manager.ParseAccess(raw)
	if err != nil {
		t.Fatal(err)
	}
	if claims.UserID != user.ID || claims.Role != RoleTeacher || claims.SessionID != "session-1" {
		t.Fatalf("unexpected claims: %#v", claims)
	}
}

func TestAccessTokenRejectsWrongSecret(t *testing.T) {
	issuer := NewTokenManager("first-secret-long-enough-for-tests", time.Minute, time.Hour)
	verifier := NewTokenManager("second-secret-long-enough-for-test", time.Minute, time.Hour)
	raw, err := issuer.Access(User{ID: "user-1", Role: RoleParticipant}, "session-1", time.Now())
	if err != nil {
		t.Fatal(err)
	}
	if _, err = verifier.ParseAccess(raw); err == nil {
		t.Fatal("expected signature validation error")
	}
}

func TestRefreshTokensAreRandomAndStoredAsHashes(t *testing.T) {
	manager := NewTokenManager("a-secret-long-enough-for-testing-only", time.Minute, time.Hour)
	raw1, hash1, _, _, err := manager.NewRefresh()
	if err != nil {
		t.Fatal(err)
	}
	raw2, hash2, _, _, err := manager.NewRefresh()
	if err != nil {
		t.Fatal(err)
	}
	if raw1 == raw2 || hash1 == hash2 {
		t.Fatal("refresh tokens must be unique")
	}
	if raw1 == hash1 || Hash(raw1) != hash1 {
		t.Fatal("refresh token hash mismatch")
	}
}
