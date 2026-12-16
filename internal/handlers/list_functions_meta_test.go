package handlers

import (
	"testing"

	"github.com/dibbla-agents/sdk-go/internal/state"
)

// A server with a description sends it in the function list's meta; one
// without sends no meta at all, exactly as before (DIB-3292).
func TestListFunctionsMeta(t *testing.T) {
	if m := listFunctionsMeta(&state.GlobalState{}); m != nil {
		t.Errorf("no description: meta = %v, want none", *m)
	}
	m := listFunctionsMeta(&state.GlobalState{ServerDescription: "CRM for Acme."})
	if m == nil || (*m)[MetaKeyServerDescription] != "CRM for Acme." || len(*m) != 1 {
		t.Errorf("meta = %v", m)
	}
}
