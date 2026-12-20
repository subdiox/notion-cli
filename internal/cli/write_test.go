package cli

import (
	"reflect"
	"testing"

	"github.com/subdiox/notion-cli/internal/notion"
)

func TestExistingRowStatusUsesPropertyOperation(t *testing.T) {
	const pageID = "row"
	coll := &notion.Record{Value: map[string]any{"schema": map[string]any{
		"stat":  map[string]any{"name": "Status", "type": "status", "options": []any{map[string]any{"id": "rev", "value": "Review"}}},
		"title": map[string]any{"name": "Name", "type": "title"},
	}}}
	e := &env{st: &notion.Store{Records: notion.RecordMap{"block": {pageID: {ID: pageID, Value: map[string]any{"type": "page"}}}}}}
	tx := notion.NewTx("space", "user", "update")
	w := &notion.Writer{Tx: tx}
	if err := e.applyPageProps(w, pageID, coll, map[string]any{"Status": "Review", "Name": "Example"}, &writeOpts{}); err != nil {
		t.Fatal(err)
	}
	if len(tx.Ops) != 2 {
		t.Fatalf("unexpected operations: %#v", tx.Ops)
	}
	want := notion.NewTx("space", "user", "update")
	want.BlockProperty(pageID, "stat", "set", []any{[]any{"Review"}})
	for _, op := range tx.Ops {
		if reflect.DeepEqual(op.Path, []string{"properties", "title"}) && op.Command == "set" {
			continue
		}
		if !reflect.DeepEqual(op, want.Ops[0]) {
			t.Errorf("unexpected operation: %#v", op)
		}
	}
}
