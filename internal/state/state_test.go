package state

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestLayoutRoundTrip(t *testing.T) {
	path := filepath.Join(t.TempDir(), "state.db")
	s, err := Open(path)
	if err != nil {
		t.Fatal(err)
	}
	want := Layout{
		Tabs: []Tab{
			{Sandbox: "b", Session: "shell-1", Kind: "shell", Title: "shell"},
			{Sandbox: "a", Session: "agent", Kind: "agent", Title: "claude", Main: true},
		},
		Active:   map[string]string{"a": "agent"},
		Selected: "a",
	}
	if err := s.SaveLayout(want); err != nil {
		t.Fatal(err)
	}
	s.Close()

	// Reopening runs no migration twice and keeps the rows.
	s, err = Open(path)
	if err != nil {
		t.Fatal(err)
	}
	defer s.Close()
	got, err := s.Layout()
	if err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(got, want) {
		t.Fatalf("got %+v, want %+v", got, want)
	}

	id, err := s.Conversation("a", "agent")
	if err != nil {
		t.Fatal(err)
	}
	if again, _ := s.Conversation("a", "agent"); again != id {
		t.Fatalf("conversation changed: %s then %s", id, again)
	}
	if err := s.ForgetSandbox("a"); err != nil {
		t.Fatal(err)
	}
	if fresh, _ := s.Conversation("a", "agent"); fresh == id {
		t.Fatal("conversation survived ForgetSandbox")
	}
	got, _ = s.Layout()
	if len(got.Tabs) != 1 || got.Tabs[0].Sandbox != "b" {
		t.Fatalf("tabs after forget: %+v", got.Tabs)
	}
}
