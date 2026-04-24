package message

import (
	"bytes"
	"net/url"
	"sort"
	"strings"

	errorpkg "github.com/gatecli/gatecli/gerror"
)

func RenderMessage(items []MessageItem) string {
	var buf bytes.Buffer
	for _, item := range items {
		item = item.Clone()
		if item.Type == "" || item.Type == "text" {
			buf.WriteString(item.Get("content"))
			continue
		}

		buf.WriteByte('[')
		buf.WriteString(item.Type)
		if len(item.Fields) > 0 {
			keys := make([]string, 0, len(item.Fields))
			for k := range item.Fields {
				keys = append(keys, k)
			}
			sort.Strings(keys)
			buf.WriteByte('?')
			for idx, key := range keys {
				if idx > 0 {
					buf.WriteByte('&')
				}
				buf.WriteString(url.QueryEscape(key))
				buf.WriteByte('=')
				buf.WriteString(url.QueryEscape(item.Fields[key]))
			}
		}
		buf.WriteByte(']')
	}
	return buf.String()
}

func parseToken(token string) (MessageItem, bool, error) {
	token = strings.TrimSpace(token)
	if token == "" {
		return MessageItem{}, false, nil
	}

	typ := token
	rawQuery := ""
	if idx := strings.IndexByte(token, '?'); idx >= 0 {
		typ = token[:idx]
		rawQuery = token[idx+1:]
	}
	typ = strings.TrimSpace(typ)
	if typ == "" || strings.ContainsAny(typ, "[] ") {
		return MessageItem{}, false, nil
	}

	item := MessageItem{Type: typ, Fields: map[string]string{}}
	if rawQuery == "" {
		return item, true, nil
	}

	values, err := url.ParseQuery(rawQuery)
	if err != nil {
		return MessageItem{}, false, errorpkg.E(errorpkg.CodeParse, "message.parseToken", "parse token query", err)
	}
	for key, list := range values {
		if len(list) == 0 {
			item.Fields[key] = ""
			continue
		}
		item.Fields[key] = list[len(list)-1]
	}
	return item, true, nil
}
