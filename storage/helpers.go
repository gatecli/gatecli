package storage

import (
	"encoding/json"
	"time"

	errorpkg "github.com/gatecli/gatecli/gerror"
	messagepkg "github.com/gatecli/gatecli/message"
)

func scanMessages(rows interface {
	Next() bool
	Scan(...any) error
	Err() error
}) ([]StoredMessage, error) {
	messages := make([]StoredMessage, 0)
	for rows.Next() {
		var id, dt, user, raw string
		if err := rows.Scan(&id, &dt, &user, &raw); err != nil {
			return nil, errorpkg.E(errorpkg.CodeStorage, "storage.scanMessages", "scan message row", err)
		}
		items, err := messagepkg.ParseMessageJSON(raw)
		if err != nil {
			return nil, errorpkg.E(errorpkg.CodeParse, "storage.scanMessages", "parse stored message", err)
		}
		parsedTime, err := time.Parse(time.RFC3339Nano, dt)
		if err != nil {
			return nil, errorpkg.E(errorpkg.CodeParse, "storage.scanMessages", "parse stored message time", err)
		}
		messages = append(messages, StoredMessage{
			ID:       id,
			DateTime: parsedTime,
			User:     user,
			Items:    items,
		})
	}
	return messages, rows.Err()
}

func normalizeMetadata(metadata any) (json.RawMessage, error) {
	switch value := metadata.(type) {
	case nil:
		return json.RawMessage("null"), nil
	case json.RawMessage:
		return append(json.RawMessage(nil), value...), nil
	case []byte:
		return append(json.RawMessage(nil), value...), nil
	case string:
		return json.RawMessage(value), nil
	default:
		data, err := json.Marshal(metadata)
		if err != nil {
			return nil, errorpkg.E(errorpkg.CodeParse, "storage.normalizeMetadata", "encode metadata", err)
		}
		return data, nil
	}
}

func scanMedia(scanner interface{ Scan(...any) error }) (StoredMedia, error) {
	var item StoredMedia
	var dt string
	var metadata string
	var downloaded int
	if err := scanner.Scan(&item.ID, &dt, &metadata, &downloaded, &item.FilePath); err != nil {
		return StoredMedia{}, errorpkg.E(errorpkg.CodeStorage, "storage.scanMedia", "scan media row", err)
	}
	parsedTime, err := time.Parse(time.RFC3339Nano, dt)
	if err != nil {
		return StoredMedia{}, errorpkg.E(errorpkg.CodeParse, "storage.scanMedia", "parse media time", err)
	}
	item.DateTime = parsedTime
	item.Metadata = json.RawMessage(metadata)
	item.Downloaded = downloaded != 0
	return item, nil
}
