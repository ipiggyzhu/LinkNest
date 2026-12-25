package auth

import (
	"context"
	"fmt"
	"strings"
	"testing"

	"github.com/ipiggyzhu/linknest/server/internal/apierr"
	"github.com/ipiggyzhu/linknest/server/internal/config"
	"github.com/ipiggyzhu/linknest/server/internal/store"
	"github.com/ipiggyzhu/linknest/server/internal/store/db"
	"github.com/ipiggyzhu/linknest/server/internal/testutil"
)

func TestOversizedPublicAuthInputsAreRejectedBeforeStorage(t *testing.T) {
	svc := &Service{}
	tooLongEmail := strings.Repeat("a", 255)

	if _, err := svc.UserLogin(context.Background(), tooLongEmail, "password"); apierr.From(err).Code != "invalid_credentials" {
		t.Fatalf("oversized login email error = %v, want invalid_credentials", err)
	}
	if _, _, err := svc.StartPasswordReset(context.Background(), tooLongEmail, "192.0.2.10"); apierr.From(err).Code != "email_too_long" {
		t.Fatalf("oversized reset email error = %v, want email_too_long", err)
	}
	if _, err := svc.CreateCLIGrant(context.Background(), strings.Repeat("x", 101), "read", "192.0.2.10"); apierr.From(err).Code != "client_name_too_long" {
		t.Fatalf("oversized CLI client name error = %v, want client_name_too_long", err)
	}
}

func TestAuthInputLengthBoundaries(t *testing.T) {
	if emailTooLong(strings.Repeat("e", maxAuthEmailBytes)) {
		t.Fatalf("email of %d bytes should be accepted", maxAuthEmailBytes)
	}
	if !emailTooLong(strings.Repeat("e", maxAuthEmailBytes+1)) {
		t.Fatalf("email longer than %d bytes should be rejected", maxAuthEmailBytes)
	}
	if clientNameTooLong(strings.Repeat("界", maxCLIClientNameRunes)) {
		t.Fatalf("client name of %d Unicode characters should be accepted", maxCLIClientNameRunes)
	}
	if !clientNameTooLong(strings.Repeat("界", maxCLIClientNameRunes+1)) {
		t.Fatalf("client name longer than %d Unicode characters should be rejected", maxCLIClientNameRunes)
	}
}

func TestPersistentRateLimitKeys(t *testing.T) {
	if cliGrantRateKey("192.0.2.10") != cliGrantRateKey("192.0.2.10") {
		t.Fatal("same source IP must use the same persistent rate key")
	}
	if cliGrantRateKey("192.0.2.10") == cliGrantRateKey("192.0.2.11") {
		t.Fatal("different source IPs must use different persistent rate keys")
	}
	if loginIPRateKey("192.0.2.10") != loginIPRateKey("192.0.2.10") || loginIPRateKey("192.0.2.10") == loginIPRateKey("192.0.2.11") {
		t.Fatal("login IP rate key must be stable per source IP")
	}
	if passwordResetIPRateKey("192.0.2.10") != passwordResetIPRateKey("192.0.2.10") || passwordResetIPRateKey("192.0.2.10") == passwordResetIPRateKey("192.0.2.11") {
		t.Fatal("password reset IP rate key must be stable per source IP")
	}
	if passwordResetRateKey(101) == passwordResetRateKey(102) {
		t.Fatal("different accounts must use different reset cooldown keys")
	}
	if cliGrantRateKey("not-an-ip") != cliGrantRateKey("") {
		t.Fatal("invalid or absent IP must normalize to one stable fallback key")
	}
	if normalizeIP("::ffff:192.0.2.10") != "192.0.2.10" {
		t.Fatal("IPv4-mapped IPv6 address must normalize to IPv4")
	}
	if rateExceeded(1, 1) || !rateExceeded(2, 1) || !rateExceeded(1, 0) {
		t.Fatal("persistent rate limit must allow the configured threshold and reject counts above it")
	}
}

func TestPublicAuthPersistentRateLimits(t *testing.T) {
	ctx := context.Background()
	st := testutil.Store(t)
	user, err := st.CreateUser(ctx, db.CreateUserParams{
		Email: "reset-target@example.com", PasswordAlgo: "md5", Uuid: "auth-limit-user", SubToken: "auth-limit-token",
	})
	if err != nil {
		t.Fatal(err)
	}
	svc, err := New(st, config.Default(), testutil.Logger())
	if err != nil {
		t.Fatal(err)
	}

	resetIP := "192.0.2.40"
	token, _, err := svc.StartPasswordReset(ctx, user.Email, resetIP)
	if err != nil || token == "" {
		t.Fatalf("first reset token = %q, error = %v", token, err)
	}
	if repeated, _, err := svc.StartPasswordReset(ctx, user.Email, "192.0.2.43"); err != nil || repeated != "" {
		t.Fatalf("repeat reset token = %q, error = %v, want hidden cooldown", repeated, err)
	}
	if missing, _, err := svc.StartPasswordReset(ctx, "missing@example.com", resetIP); err != nil || missing != "" {
		t.Fatalf("unknown-account reset token = %q, error = %v, want hidden miss", missing, err)
	}
	for i := 2; i < maxPasswordResetsPerIP; i++ {
		if repeated, _, err := svc.StartPasswordReset(ctx, fmt.Sprintf("missing-%d@example.com", i), resetIP); err != nil || repeated != "" {
			t.Fatalf("reset request %d = %q, error = %v, want hidden miss", i+1, repeated, err)
		}
	}
	if limited, _, err := svc.StartPasswordReset(ctx, "another-missing@example.com", resetIP); err != nil || limited != "" {
		t.Fatalf("reset above IP limit = %q, error = %v, want hidden rate limit", limited, err)
	}
	cooldown, err := st.GetAuthFailure(ctx, passwordResetRateKey(user.ID))
	if err != nil || cooldown.LockedUntil == nil {
		t.Fatalf("account cooldown state = %+v, error = %v", cooldown, err)
	}
	resetIPState, err := st.GetAuthFailure(ctx, passwordResetIPRateKey(resetIP))
	if err != nil || resetIPState.LockedUntil == nil {
		t.Fatalf("password reset IP state = %+v, error = %v", resetIPState, err)
	}

	cliIP := "192.0.2.41"
	for i := int32(0); i < maxCLIGrantsPerIP; i++ {
		if _, err := svc.CreateCLIGrant(ctx, "LinkNest CLI", "read", cliIP); err != nil {
			t.Fatalf("CLI grant %d failed before threshold: %v", i+1, err)
		}
	}
	if _, err := svc.CreateCLIGrant(ctx, "LinkNest CLI", "read", cliIP); apierr.From(err).Code != "cli_grant_rate_limited" {
		t.Fatalf("CLI grant above threshold error = %v", err)
	}

	loginIP := "192.0.2.42"
	for i := int32(0); i < maxLoginAttemptsPerIP; i++ {
		_, err := svc.UserLoginFromIP(ctx, fmt.Sprintf("missing-%d@example.com", i), "wrong", loginIP)
		if apierr.From(err).Code != "invalid_credentials" {
			t.Fatalf("login %d error = %v, want invalid_credentials", i+1, err)
		}
	}
	if _, err := svc.UserLoginFromIP(ctx, "another-missing@example.com", "wrong", loginIP); apierr.From(err).Code != "login_rate_limited" {
		t.Fatalf("login above IP threshold error = %v", err)
	}
	if _, err := st.GetAuthFailure(ctx, "login:missing-0@example.com"); !store.IsNotFound(err) {
		t.Fatalf("unknown login should not create an account failure row, error = %v", err)
	}

	ipFailures, err := st.GetAuthFailure(ctx, loginIPRateKey(loginIP))
	if err != nil || ipFailures.LockedUntil == nil {
		t.Fatalf("login IP rate state = %+v, error = %v", ipFailures, err)
	}
}
