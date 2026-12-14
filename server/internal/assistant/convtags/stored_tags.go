package convtags

import "encoding/json"

// RenameStoredTags applies a rename to the list at path without dropping the other fields of a
// saved message. A nil result means to keep the original bytes, including an absent checkpoint.
func RenameStoredTags(raw []byte, path []string, from, to string) ([]byte, error) {
	if len(raw) == 0 {
		return nil, nil
	}
	if len(path) == 0 {
		var tags []string
		if err := json.Unmarshal(raw, &tags); err != nil {
			return nil, err
		}
		next, changed := Renamed(tags, from, to)
		if !changed {
			return nil, nil
		}
		return json.Marshal(next)
	}
	var object map[string]json.RawMessage
	if err := json.Unmarshal(raw, &object); err != nil {
		return nil, err
	}
	next, err := RenameStoredTags(object[path[0]], path[1:], from, to)
	if next == nil || err != nil {
		return nil, err
	}
	object[path[0]] = next
	return json.Marshal(object)
}

// RenamePendingTags renames from to to in an accepted message's default tags and in its saved first turn's: both
// supply defaults after recovery, so a group rename reaches them in the same conditional write.
func RenamePendingTags(from, to string) func(payload, checkpoint []byte) ([]byte, []byte, error) {
	return func(payload, checkpoint []byte) ([]byte, []byte, error) {
		var err error
		payload, err = RenameStoredTags(payload, []string{"Message", "default_tags"}, from, to)
		if err != nil {
			return nil, nil, err
		}
		checkpoint, err = RenameStoredTags(checkpoint, []string{"turn", "start", "default_tags"}, from, to)
		return payload, checkpoint, err
	}
}
