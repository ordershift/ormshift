package sqlserver

import "testing"

func TestColumnTypesQueryFunc(t *testing.T) {
	got := columnTypesQueryFunc(newSQLServerBuilder())("user")
	want := "SELECT * FROM [user] WHERE 1=0"
	if got != want {
		t.Errorf("columnTypesQueryFunc = %q, want %q", got, want)
	}
}
