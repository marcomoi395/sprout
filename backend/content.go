package main

import (
	"bytes"
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"path/filepath"
	"strings"

	"github.com/gabriel-vasile/mimetype"
	"github.com/jackc/pgx/v5/pgxpool"
)

type entryMedia struct {
	Path      string `json:"path"`
	MediaType string `json:"mediaType"`
	SHA256    string `json:"sha256"`
}

func saveSharedEntry(ctx context.Context, db *pgxpool.Pool, raw []byte, mediaRoot string) error {
	if err := validateEntryJSON(raw); err != nil {
		return err
	}
	var in entry
	if err := json.Unmarshal(raw, &in); err != nil {
		return fmt.Errorf("invalid entry: %w", err)
	}
	license := ""
	if in.Source.License != nil {
		license = strings.TrimSpace(*in.Source.License)
	}
	if license != "CC0-1.0" {
		return errors.New("entry source.license must allow publication")
	}
	if err := validateEntryMedia(in, mediaRoot); err != nil {
		return err
	}

	pos := in.POS
	if pos == nil {
		pos = []string{}
	}
	examples := in.Examples
	if examples == nil {
		examples = []entryExample{}
	}
	tags := in.Tags
	if tags == nil {
		tags = []string{}
	}
	tag, err := db.Exec(ctx, `
		INSERT INTO entries (id, owner_id, term, pos, ipa, translation, definition, examples,
		                     audio, image, collection, topic, license, tags)
		VALUES ($1, NULL, $2, $3, $4, $5, $6, $7, $8, $9, $10, $11, $12, $13)
		ON CONFLICT (id) DO UPDATE SET
			term = EXCLUDED.term, pos = EXCLUDED.pos, ipa = EXCLUDED.ipa,
			translation = EXCLUDED.translation, definition = EXCLUDED.definition,
			examples = EXCLUDED.examples, audio = EXCLUDED.audio, image = EXCLUDED.image,
			collection = EXCLUDED.collection, topic = EXCLUDED.topic,
			license = EXCLUDED.license, tags = EXCLUDED.tags
		WHERE entries.owner_id IS NULL`,
		in.ID, in.Term, pos, in.IPA, in.Translation, in.Definition, examples,
		jsonMedia(in.Audio), jsonMedia(in.Image), in.Source.Collection, in.Source.Topic,
		in.Source.License, tags)
	if err != nil {
		return err
	}
	if tag.RowsAffected() == 0 {
		return fmt.Errorf("entry id %q belongs to a private entry", in.ID)
	}
	return nil
}

func validateEntryJSON(raw []byte) error {
	schema, err := compileContractSchema("vocabulary.v1.schema.json")
	if err != nil {
		return err
	}
	var document any
	if err := json.Unmarshal(raw, &document); err != nil {
		return fmt.Errorf("invalid JSON: %w", err)
	}
	if err := schema.Validate(document); err != nil {
		return fmt.Errorf("entry contract: %w", err)
	}
	return nil
}

func jsonMedia(raw json.RawMessage) []byte {
	if len(raw) == 0 {
		return nil
	}
	return raw
}

func validateEntryMedia(in entry, mediaRoot string) error {
	for _, field := range []struct {
		name string
		data json.RawMessage
	}{{"audio", in.Audio}, {"image", in.Image}} {
		if len(field.data) == 0 || bytes.Equal(field.data, []byte("null")) {
			continue
		}
		var media entryMedia
		if err := json.Unmarshal(field.data, &media); err != nil {
			return fmt.Errorf("entry %s is invalid: %w", field.name, err)
		}
		if err := validateLocalMedia(mediaRoot, media, field.name); err != nil {
			return fmt.Errorf("entry %s %q: %w", field.name, media.Path, err)
		}
	}
	return nil
}

func validateLocalMedia(mediaRoot string, media entryMedia, expectedKind string) error {
	content, err := readLocalMedia(mediaRoot, media.Path)
	if err != nil {
		return err
	}
	digest := sha256.Sum256(content)
	if got := hex.EncodeToString(digest[:]); got != media.SHA256 {
		return fmt.Errorf("has SHA-256 %s, want %s", got, media.SHA256)
	}
	got := mimetype.Detect(content).String()
	if got != media.MediaType {
		return fmt.Errorf("has media type %s, want %s", got, media.MediaType)
	}
	if !strings.HasPrefix(got, expectedKind+"/") {
		return fmt.Errorf("has media type %s, want %s media", got, expectedKind)
	}
	return nil
}

func readLocalMedia(root, path string) ([]byte, error) {
	if path == "" || strings.HasPrefix(path, "/") || strings.Contains(path, "..") ||
		strings.Contains(path, "://") || !filepath.IsLocal(path) {
		return nil, errors.New("media path must be local")
	}
	root, err := filepath.Abs(root)
	if err != nil {
		return nil, err
	}
	target, err := filepath.EvalSymlinks(filepath.Join(root, filepath.FromSlash(path)))
	if err != nil {
		return nil, err
	}
	resolvedRoot, err := filepath.EvalSymlinks(root)
	if err != nil {
		return nil, err
	}
	rel, err := filepath.Rel(resolvedRoot, target)
	if err != nil || rel == ".." || strings.HasPrefix(rel, ".."+string(filepath.Separator)) {
		return nil, errors.New("media path escapes the media root")
	}
	return os.ReadFile(target)
}
