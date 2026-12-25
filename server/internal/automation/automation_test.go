package automation

import (
	"context"
	"encoding/json"
	"strconv"
	"testing"

	"github.com/ipiggyzhu/linknest/server/internal/change"
	"github.com/ipiggyzhu/linknest/server/internal/store/db"
	"github.com/ipiggyzhu/linknest/server/internal/testutil"
)

type countingMailer struct{ calls int }

func (m *countingMailer) Send(context.Context, string, string, string) error {
	m.calls++
	return nil
}

func TestDispatchActionsOncePersistsCompletion(t *testing.T) {
	ctx := context.Background()
	st := testutil.Store(t)
	u, err := st.CreateUser(ctx, db.CreateUserParams{
		Email: "dispatch@example.com", PasswordAlgo: "argon2id", Uuid: "dispatch-user", SubToken: "dispatch-token",
	})
	if err != nil {
		t.Fatal(err)
	}
	if _, err := st.Pool.Exec(ctx, `INSERT INTO automation_rules (name, event_kind, action, params)
		VALUES ('send event mail', 'ticket_created', 'email_user', $1)`, json.RawMessage(`{"subject":"Notice","body":"{{message}}"}`)); err != nil {
		t.Fatal(err)
	}
	event, err := st.InsertEvent(ctx, db.InsertEventParams{
		Kind: "ticket_created", Severity: "info", Subject: "user:" + strconv.FormatInt(u.ID, 10), Message: "event message", Payload: []byte(`{}`),
	})
	if err != nil {
		t.Fatal(err)
	}
	mailer := &countingMailer{}
	d := New(st, nil, (*change.Engine)(nil), mailer, Config{}, testutil.Logger())
	for i := 0; i < 2; i++ {
		if err := d.DispatchActionsOnce(ctx, event.ID); err != nil {
			t.Fatal(err)
		}
	}
	if mailer.calls != 1 {
		t.Fatalf("action executed %d times, want exactly once", mailer.calls)
	}
	var marked bool
	if err := st.Pool.QueryRow(ctx, "SELECT automation_dispatched_at IS NOT NULL FROM events WHERE id=$1", event.ID).Scan(&marked); err != nil || !marked {
		t.Fatalf("dispatch marker = %t err=%v, want complete", marked, err)
	}
}
