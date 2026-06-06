package adminuser

import (
	"strings"
	"testing"
)

func TestUpsertAdminSQLTargetsUsersTable(t *testing.T) {
	sql := UpsertAdminSQL()
	for _, want := range []string{
		"INSERT INTO users",
		"ON CONFLICT (email)",
		"is_admin = true",
	} {
		if !strings.Contains(sql, want) {
			t.Fatalf("expected SQL to contain %q:\n%s", want, sql)
		}
	}
}
