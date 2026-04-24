package message

import (
	"strings"

	errorpkg "github.com/gatecli/gatecli/gerror"
)

func ParseMessage(input string) ([]MessageItem, error) {
	items := make([]MessageItem, 0)
	for len(input) > 0 {
		open := strings.IndexByte(input, '[')
		if open < 0 {
			items = appendText(items, input)
			break
		}
		if open > 0 {
			items = appendText(items, input[:open])
			input = input[open:]
		}

		close := strings.IndexByte(input, ']')
		if close < 0 {
			items = appendText(items, input)
			break
		}

		token := input[1:close]
		parsed, ok, err := parseToken(token)
		if err != nil {
			return nil, errorpkg.E(errorpkg.CodeInvalidMessage, "message.ParseMessage", "parse message token", err)
		}
		if ok {
			items = append(items, parsed)
		} else {
			items = appendText(items, input[:close+1])
		}
		input = input[close+1:]
	}
	return normalizeTextItems(items), nil
}

func ParseMessageInput(input string, jsonMode bool) ([]MessageItem, error) {
	if jsonMode {
		return ParseMessageJSON(input)
	}
	return ParseMessage(input)
}

func appendText(items []MessageItem, content string) []MessageItem {
	if content == "" {
		return items
	}
	if len(items) > 0 && (items[len(items)-1].Type == "" || items[len(items)-1].Type == "text") {
		items[len(items)-1].Set("content", items[len(items)-1].Get("content")+content)
		return items
	}
	return append(items, TextItem(content))
}

func normalizeTextItems(items []MessageItem) []MessageItem {
	out := make([]MessageItem, 0, len(items))
	for _, item := range items {
		item = item.Clone()
		if item.Type == "" {
			item.Type = "text"
		}
		if item.Type == "text" {
			out = appendText(out, item.Get("content"))
			continue
		}
		out = append(out, item)
	}
	return out
}
