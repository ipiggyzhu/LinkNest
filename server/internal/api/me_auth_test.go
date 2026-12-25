package api

import (
	"context"
	"encoding/json"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"

	"github.com/ipiggyzhu/linknest/server/internal/auth"
	"github.com/ipiggyzhu/linknest/server/internal/config"
	"github.com/ipiggyzhu/linknest/server/internal/notify"
	"github.com/ipiggyzhu/linknest/server/internal/store/db"
	"github.com/ipiggyzhu/linknest/server/internal/testutil"
)

type discardResetMailer struct{}

func (discardResetMailer) Send(context.Context, string, string, string) error { return nil }

func TestMeForgotDoesNotRevealAccountOrCooldown(t *testing.T) {
	ctx := context.Background()
	st := testutil.Store(t)
	if _, err := st.CreateUser(ctx, db.CreateUserParams{
		Email: "known@example.com", PasswordAlgo: "argon2id", Uuid: "known-user-uuid", SubToken: "known-user-token",
	}); err != nil {
		t.Fatal(err)
	}

	cfg := config.Default()
	authService, err := auth.New(st, cfg, testutil.Logger())
	if err != nil {
		t.Fatal(err)
	}
	s := &Server{d: Deps{Auth: authService, Cfg: cfg, Mailer: notify.Mailer(discardResetMailer{}), Log: testutil.Logger()}}
	known := callMeForgot(s, "known@example.com", "192.0.2.30:1234")
	cooledDown := callMeForgot(s, "known@example.com", "192.0.2.30:1234")
	unknown := callMeForgot(s, "missing@example.com", "192.0.2.30:1234")
	if known.Code != cooledDown.Code || known.Code != unknown.Code {
		t.Fatalf("forgot statuses differ: known=%d cooldown=%d unknown=%d", known.Code, cooledDown.Code, unknown.Code)
	}
	if known.Body.String() != cooledDown.Body.String() || known.Body.String() != unknown.Body.String() {
		t.Fatalf("forgot bodies differ:\nknown: %s\ncooldown: %s\nunknown: %s", known.Body, cooledDown.Body, unknown.Body)
	}
	var body map[string]any
	if err := json.Unmarshal(known.Body.Bytes(), &body); err != nil {
		t.Fatal(err)
	}
	if body["sent"] != true || body["expires_in"] != float64(1800) {
		t.Fatalf("forgot response: %s", strings.TrimSpace(known.Body.String()))
	}
}

func callMeForgot(s *Server, email, remoteAddr string) *httptest.ResponseRecorder {
	gin.SetMode(gin.TestMode)
	response := httptest.NewRecorder()
	c, _ := gin.CreateTestContext(response)
	c.Request = httptest.NewRequest("POST", "/api/v1/me/password:forgot", strings.NewReader(`{"email":"`+email+`"}`))
	c.Request.RemoteAddr = remoteAddr
	s.meForgot(c)
	return response
}
