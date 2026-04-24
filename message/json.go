package message

import (
	"encoding/json"
	"fmt"

	errorpkg "github.com/gatecli/gatecli/gerror"
)

func (m MessageItem) MarshalJSON() ([]byte, error) {
	payload := map[string]string{"type": m.Type}
	for k, v := range m.Fields {
		payload[k] = v
	}
	return json.Marshal(payload)
}

func (m *MessageItem) UnmarshalJSON(data []byte) error {
	var payload map[string]any
	if err := json.Unmarshal(data, &payload); err != nil {
		return err
	}

	typ, ok := payload["type"]
	if !ok {
		return errorpkg.E(errorpkg.CodeInvalidMessage, "message.MessageItem.UnmarshalJSON", "message item missing type", nil)
	}

	m.Type = fmt.Sprint(typ)
	m.Fields = map[string]string{}
	for k, v := range payload {
		if k == "type" {
			continue
		}
		switch x := v.(type) {
		case string:
			m.Fields[k] = x
		case nil:
			m.Fields[k] = ""
		default:
			m.Fields[k] = fmt.Sprint(x)
		}
	}
	return nil
}

func ParseMessageJSON(input string) ([]MessageItem, error) {
	var items []MessageItem
	if err := json.Unmarshal([]byte(input), &items); err != nil {
		return nil, errorpkg.E(errorpkg.CodeParse, "message.ParseMessageJSON", "decode message JSON", err)
	}
	return normalizeTextItems(items), nil
}

func MarshalMessageJSON(items []MessageItem) ([]byte, error) {
	return json.Marshal(items)
}
