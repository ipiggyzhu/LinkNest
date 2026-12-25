package db

import (
	"context"
	"errors"
	"reflect"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

type machineRolesTestDB struct {
	query string
	args  []any
	row   pgx.Row
	err   error
}

func (d *machineRolesTestDB) Exec(_ context.Context, query string, args ...any) (pgconn.CommandTag, error) {
	d.query = query
	d.args = append([]any(nil), args...)
	return pgconn.NewCommandTag("DELETE 1"), d.err
}

func TestDeleteMachineRolesRemovesHostLabels(t *testing.T) {
	fake := &machineRolesTestDB{}
	if err := New(fake).DeleteMachineRoles(context.Background(), "home-01"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fake.query, "DELETE FROM machine_roles WHERE host = $1") {
		t.Fatalf("query does not delete machine role row: %s", fake.query)
	}
	if len(fake.args) != 1 || fake.args[0] != "home-01" {
		t.Fatalf("query args = %#v", fake.args)
	}
}

func TestLockMachineRoleHostSerializesRoleUpdates(t *testing.T) {
	fake := &machineRolesTestDB{}
	if err := New(fake).LockMachineRoleHost(context.Background(), "home-01"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fake.query, "pg_advisory_xact_lock(hashtextextended($1, 0))") {
		t.Fatalf("query does not serialize updates for the host: %s", fake.query)
	}
	if len(fake.args) != 1 || fake.args[0] != "home-01" {
		t.Fatalf("query args = %#v", fake.args)
	}
}

func TestLockMachineRolesLocksTheHostRow(t *testing.T) {
	fake := &machineRolesTestDB{row: machineRolesTestRow{host: "home-01", roles: []string{"landing"}}}
	if _, err := New(fake).LockMachineRoles(context.Background(), "home-01"); err != nil {
		t.Fatal(err)
	}
	if !strings.Contains(fake.query, "WHERE host = $1 FOR UPDATE") {
		t.Fatalf("query does not lock the host role row: %s", fake.query)
	}
}

func (*machineRolesTestDB) Query(context.Context, string, ...any) (pgx.Rows, error) {
	return nil, errors.New("unexpected Query")
}

func (d *machineRolesTestDB) QueryRow(_ context.Context, query string, args ...any) pgx.Row {
	d.query = query
	d.args = append([]any(nil), args...)
	return d.row
}

type machineRolesTestRow struct {
	host      string
	roles     []string
	updatedAt time.Time
	err       error
}

func (r machineRolesTestRow) Scan(dest ...any) error {
	if r.err != nil {
		return r.err
	}
	*dest[0].(*string) = r.host
	*dest[1].(*[]string) = append([]string(nil), r.roles...)
	*dest[2].(*time.Time) = r.updatedAt
	return nil
}

func TestSetMachineRolesUpsertsHostAndRoles(t *testing.T) {
	updatedAt := time.Date(2026, 12, 24, 1, 2, 3, 0, time.UTC)
	fake := &machineRolesTestDB{row: machineRolesTestRow{host: "home-01", roles: []string{"front", "landing"}, updatedAt: updatedAt}}
	got, err := New(fake).SetMachineRoles(context.Background(), SetMachineRolesParams{Host: "home-01", Roles: []string{"front", "landing"}})
	if err != nil {
		t.Fatal(err)
	}
	if got.Host != "home-01" || !reflect.DeepEqual(got.Roles, []string{"front", "landing"}) || !got.UpdatedAt.Equal(updatedAt) {
		t.Fatalf("role row = %#v", got)
	}
	if !strings.Contains(fake.query, "ON CONFLICT (host)") || !strings.Contains(fake.query, "RETURNING host, roles, updated_at") {
		t.Fatalf("query does not upsert and return machine roles: %s", fake.query)
	}
	if len(fake.args) != 2 || fake.args[0] != "home-01" || !reflect.DeepEqual(fake.args[1], []string{"front", "landing"}) {
		t.Fatalf("query args = %#v", fake.args)
	}
}
