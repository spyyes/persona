package convtags

import (
	"encoding/json"
	"fmt"
	"strings"

	"github.com/nwverse/persona/server/internal/assistantwire"
)

// TagsOf is conversation id's tags in the book; nil for none.
func (r Records) TagsOf(id string) []string { return r[id].tags() }

// ToolProposal is the confirmation card's payload for conversation_tags_set: the resolved conversation and only the
// exact tags the write will save.
func ToolProposal(id string, tags []string) ([]byte, error) {
	return json.Marshal(struct {
		ID   string   `json:"id"`
		Tags []string `json:"tags"`
	}{id, tags})
}

// OneGroupNote is what conversation_tags_set adds when asked tags (normalized) were dropped because a conversation is
// in one group at a time; "" when none was.
func OneGroupNote(asked, kept []string, groups []assistantwire.ConversationGroup) string {
	if list, err := NormalizeTags(asked); err != nil || len(list) <= len(kept) {
		return ""
	}
	return " A conversation is in one group at a time, so it keeps only the group it moves to: " + GroupOf(kept, groups) + "."
}

// ToolReply is conversation_tags_set's answer for conversation id named name: the tags kept, whether they changed,
// whether it is the calling conversation, and the one-group note.
func ToolReply(name, id string, self bool, kept []string, changed bool, oneGroup string) string {
	switch {
	case len(kept) == 0:
		if changed {
			// i18n-ignore: MCP tool output for the model; 「」 quotes conversation names like the neighboring conversation tools
			return fmt.Sprintf("Cleared every tag of 「%s」.", name)
		}
		// i18n-ignore: MCP tool output for the model; 「」 quotes conversation names like the neighboring conversation tools
		return fmt.Sprintf("「%s」 has no tags already.", name)
	case !changed:
		// i18n-ignore: MCP tool output for the model; 「」 quotes conversation names like the neighboring conversation tools
		return fmt.Sprintf("「%s」 already carries exactly these tags: %s.%s", name, strings.Join(kept, ", "), oneGroup)
	case self:
		return fmt.Sprintf("Tagged this conversation with: %s.%s", strings.Join(kept, ", "), oneGroup)
	default:
		// i18n-ignore: MCP tool output for the model; 「」 quotes conversation names like the neighboring conversation tools
		return fmt.Sprintf("Set the tags of 「%s」 (%s) to: %s.%s", name, id, strings.Join(kept, ", "), oneGroup)
	}
}
