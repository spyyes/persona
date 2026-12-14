package integration_test

import (
	"cmp"
	"context"
	"encoding/json"
	"net/http"
	"os"
	"strings"
	"testing"

	"github.com/nwverse/persona/server/internal/assistant"
	g "github.com/nwverse/persona/server/internal/assistant/convtags/grouptest"
	"github.com/nwverse/persona/server/internal/assistant/knowledge"
	"github.com/nwverse/persona/server/internal/assistant/platform/platformtest"
	"github.com/nwverse/persona/server/internal/assistant/settings"
	w "github.com/nwverse/persona/server/internal/assistantwire"
	"github.com/nwverse/persona/server/internal/db/dbtest"
	"github.com/nwverse/persona/server/internal/kb"
	_ "github.com/nwverse/persona/server/internal/modules/all" // link the same task-workspace routes as the manager
	"github.com/nwverse/persona/server/internal/testhome"
)

func TestMain(m *testing.M) { os.Exit(testhome.Main(func() int { return dbtest.Main(m) })) }

// kbNode is a computer whose hub turns the knowledge base on.
type kbNode struct{ *g.Node }

func (n kbNode) Hello(ctx context.Context) (w.Hello, error) {
	h, err := n.Node.Hello(ctx)
	h.KB = &w.KBSettings{}
	return h, err
}

func manager(t *testing.T) *assistant.Service {
	t.Helper()
	dir := t.TempDir()
	st, err := kb.NewStore(dir)
	if err != nil {
		t.Fatal(err)
	}
	for _, p := range []*kb.Project{{Slug: "release-train", Name: "Release Train", Status: "active"}, {Slug: "garden", Name: "Garden", Status: "active"}} {
		if err := st.PutProject(p); err != nil {
			t.Fatal(err)
		}
	}
	store := new(platformtest.MemStore)
	g.Put(t, store, settings.ProfileKey, assistant.Settings{MachineID: "mac", Main: g.Main})
	s := assistant.New(assistant.Options{Hub: g.ObservedHub{Hub: kbNode{g.Inventory("mac", g.Main, g.Other)}},
		Store: func() assistant.Store { return store }, KB: &knowledge.Options{Dir: dir}})
	return s
}

func call(t *testing.T, s *assistant.Service, self, name, args string) string {
	t.Helper()
	res := s.Tool(t.Context(), w.ToolCall{MachineID: "mac", SessionID: self, Name: name, Arguments: json.RawMessage(args)})
	if len(res.Content) == 0 {
		t.Fatalf("%s: no result", name)
	}
	if res.IsError {
		t.Fatalf("%s: %s", name, res.Content[0].Text)
	}
	return res.Content[0].Text
}

// A conversation put in a project hands it down: todo_create without a project inherits it, an explicit one wins,
// the Tasks board's "By project" groups both, conversations_list shows it, and the apps read the binding with its
// name; conversation_tags_set can take it out again together with new tags.
func TestConversationProjectInheritedAndGrouped(t *testing.T) {
	s := manager(t)
	if got := call(t, s, g.Other, "conversation_tags_set", `{"id":"`+g.Other+`","project":"Release Train"}`); !strings.Contains(got, "project release-train") {
		t.Fatalf("bind: %s", got)
	}
	if got := call(t, s, g.Other, "conversations_list", `{}`); !strings.Contains(got, "project: release-train") {
		t.Fatalf("list: %s", got)
	}
	for title, project := range map[string]string{"Draft the notes": "", "Water the beds": "garden"} {
		if got := call(t, s, g.Other, "todo_create", `{"title":"`+title+`","project":"`+project+`"}`); !strings.Contains(got, "project "+cmp.Or(project, "release-train")) {
			t.Fatalf("%s: %s", title, got)
		}
	}
	var board struct{ Board *w.TodoBoardProjection }
	if err := json.Unmarshal(new(g.Trace).Do(t, s, http.MethodGet, "/api/v1/todos", "", 200).Body.Bytes(), &board); err != nil || board.Board == nil {
		t.Fatalf("board: %v", err)
	}
	grouped := map[string]int{}
	for _, gr := range board.Board.ProjectGroups {
		grouped[gr.Project] += len(gr.TodoIds)
	}
	if grouped["release-train"] != 1 || grouped["garden"] != 1 {
		t.Fatalf("board project groups: %v", grouped)
	}
	var view w.ConversationProjectView
	_ = json.Unmarshal(new(g.Trace).Do(t, s, http.MethodGet, g.Root+"/conversations/"+g.Other+"/project", "", 200).Body.Bytes(), &view)
	if view.Project != "release-train" || view.Name != "Release Train" {
		t.Fatalf("view: %+v", view)
	}
	if got := call(t, s, g.Other, "conversation_tags_set", `{"id":"`+g.Other+`","tags":["ops"],"project":""}`); !strings.Contains(got, "no project") || !strings.Contains(got, "ops") {
		t.Fatalf("tags and unbind: %s", got)
	}
}
