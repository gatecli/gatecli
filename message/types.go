package message

// MessageItem is the normalized message fragment exchanged between gatecli and a backend service.
//
// The item is serialized as a flat JSON object where Type becomes the top-level
// "type" field and Fields are emitted as sibling properties.
type MessageItem struct {
	Type   string
	Fields map[string]string
}

func TextItem(content string) MessageItem {
	return MessageItem{
		Type: "text",
		Fields: map[string]string{
			"content": content,
		},
	}
}

func (m MessageItem) Clone() MessageItem {
	clone := MessageItem{Type: m.Type}
	if len(m.Fields) == 0 {
		return clone
	}
	clone.Fields = make(map[string]string, len(m.Fields))
	for k, v := range m.Fields {
		clone.Fields[k] = v
	}
	return clone
}

func (m MessageItem) Get(key string) string {
	if m.Fields == nil {
		return ""
	}
	return m.Fields[key]
}

func (m *MessageItem) Set(key, value string) {
	if m.Fields == nil {
		m.Fields = map[string]string{}
	}
	m.Fields[key] = value
}

func CloneItems(items []MessageItem) []MessageItem {
	out := make([]MessageItem, 0, len(items))
	for _, item := range items {
		out = append(out, item.Clone())
	}
	return out
}
