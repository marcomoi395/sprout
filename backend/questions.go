package main

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/gabriel-vasile/mimetype"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type questionSetSource struct {
	Collection string  `json:"collection"`
	Test       *int    `json:"test,omitempty"`
	License    *string `json:"license,omitempty"`
}

type questionSet struct {
	SchemaVersion int               `json:"schemaVersion"`
	ID            string            `json:"id"`
	Exam          string            `json:"exam"`
	Part          int               `json:"part"`
	Source        questionSetSource `json:"source"`
	OptionsHidden *bool             `json:"optionsHidden,omitempty"`
	Stimuli       json.RawMessage   `json:"stimuli,omitempty"`
	Questions     []question        `json:"questions"`
	Tags          *[]string         `json:"tags,omitempty"`
}

type question struct {
	Number      int              `json:"number"`
	Type        string           `json:"type"`
	Prompt      *questionPrompt  `json:"prompt,omitempty"`
	Options     []questionOption `json:"options"`
	Answer      []string         `json:"answer"`
	Explanation *string          `json:"explanation,omitempty"`
}

type questionPrompt struct {
	Text        string  `json:"text"`
	Translation *string `json:"translation,omitempty"`
}

type questionOption struct {
	ID          string  `json:"id"`
	Text        string  `json:"text"`
	Translation *string `json:"translation,omitempty"`
}

type questionStimulus struct {
	Type        string             `json:"type"`
	Media       *entryMedia        `json:"media,omitempty"`
	Text        *string            `json:"text,omitempty"`
	Translation *string            `json:"translation,omitempty"`
	Transcript  *[]questionSegment `json:"transcript,omitempty"`
}

type questionSegment struct {
	Speaker     *string `json:"speaker,omitempty"`
	Text        string  `json:"text"`
	Translation *string `json:"translation,omitempty"`
	EvidenceFor *[]int  `json:"evidenceFor,omitempty"`
}

func validateQuestionSet(raw []byte, mediaRoot string) (questionSet, error) {
	schema, err := compileContractSchema("question.v2.schema.json")
	if err != nil {
		return questionSet{}, err
	}
	var document any
	if err := json.Unmarshal(raw, &document); err != nil {
		return questionSet{}, fmt.Errorf("invalid JSON: %w", err)
	}
	if err := schema.Validate(document); err != nil {
		return questionSet{}, fmt.Errorf("question set contract: %w", err)
	}
	var set questionSet
	if err := json.Unmarshal(raw, &set); err != nil {
		return questionSet{}, fmt.Errorf("invalid question set: %w", err)
	}
	if err := validateQuestionRules(set); err != nil {
		return questionSet{}, err
	}
	if err := validateQuestionMedia(set, mediaRoot); err != nil {
		return questionSet{}, err
	}
	return set, nil
}

func validateQuestionRules(set questionSet) error {
	first, last, minQuestions, maxQuestions := questionPartRules(set.Part)
	if len(set.Questions) < minQuestions || len(set.Questions) > maxQuestions {
		if minQuestions == maxQuestions {
			return fmt.Errorf("part %d needs %d questions", set.Part, minQuestions)
		}
		return fmt.Errorf("part %d needs %d to %d questions", set.Part, minQuestions, maxQuestions)
	}
	numbers := make(map[int]bool, len(set.Questions))
	for _, item := range set.Questions {
		if item.Number < first || item.Number > last {
			return fmt.Errorf("question %d is outside part %d range %d-%d", item.Number, set.Part, first, last)
		}
		if numbers[item.Number] {
			return fmt.Errorf("question number %d is repeated in this set", item.Number)
		}
		numbers[item.Number] = true
		if (set.Part == 1 || set.Part == 6) && item.Prompt != nil {
			return fmt.Errorf("part %d question %d must omit prompt", set.Part, item.Number)
		}
		optionIDs := []string{"A", "B", "C", "D"}
		if set.Part == 2 {
			optionIDs = optionIDs[:3]
		}
		if len(item.Options) != len(optionIDs) {
			return fmt.Errorf("question %d needs %d options", item.Number, len(optionIDs))
		}
		for i, option := range item.Options {
			if option.ID != optionIDs[i] {
				return fmt.Errorf("question %d option %d must be %s", item.Number, i+1, optionIDs[i])
			}
		}
		if len(item.Answer) != 1 || !contains(optionIDs, item.Answer[0]) {
			return fmt.Errorf("question %d answer must be one of its option ids", item.Number)
		}
	}
	var stimuli []questionStimulus
	if len(set.Stimuli) != 0 {
		if err := json.Unmarshal(set.Stimuli, &stimuli); err != nil {
			return fmt.Errorf("invalid stimuli: %w", err)
		}
	}
	for _, stimulus := range stimuli {
		if stimulus.Transcript == nil {
			continue
		}
		for _, segment := range *stimulus.Transcript {
			if segment.EvidenceFor == nil {
				continue
			}
			for _, number := range *segment.EvidenceFor {
				if !numbers[number] {
					return fmt.Errorf("evidenceFor question %d is outside this set", number)
				}
			}
		}
	}
	return nil
}

func questionPartRules(part int) (first, last, minQuestions, maxQuestions int) {
	switch part {
	case 1:
		return 1, 6, 1, 1
	case 2:
		return 7, 31, 1, 1
	case 3:
		return 32, 70, 3, 3
	case 4:
		return 71, 100, 3, 3
	case 5:
		return 101, 130, 1, 1
	case 6:
		return 131, 146, 4, 4
	case 7:
		return 147, 200, 2, 5
	default:
		return 0, 0, 0, 0
	}
}

func contains(values []string, want string) bool {
	for _, value := range values {
		if value == want {
			return true
		}
	}
	return false
}

func validateQuestionMedia(set questionSet, mediaRoot string) error {
	var stimuli []questionStimulus
	if len(set.Stimuli) == 0 {
		return nil
	}
	if err := json.Unmarshal(set.Stimuli, &stimuli); err != nil {
		return fmt.Errorf("invalid stimuli: %w", err)
	}
	for _, stimulus := range stimuli {
		if stimulus.Media == nil {
			continue
		}
		content, err := readLocalMedia(mediaRoot, stimulus.Media.Path)
		if errors.Is(err, os.ErrNotExist) && isQuestionExamplePlaceholder(set, stimulus, *stimulus.Media) {
			continue
		}
		if err != nil {
			return fmt.Errorf("stimulus media %q: %w", stimulus.Media.Path, err)
		}
		digest := sha256.Sum256(content)
		if got := hex.EncodeToString(digest[:]); got != stimulus.Media.SHA256 {
			return fmt.Errorf("stimulus media %q has SHA-256 %s, want %s", stimulus.Media.Path, got, stimulus.Media.SHA256)
		}
		if got := mimetype.Detect(content).String(); got != stimulus.Media.MediaType {
			return fmt.Errorf("stimulus media %q has media type %s, want %s", stimulus.Media.Path, got, stimulus.Media.MediaType)
		}
	}
	return nil
}

func isQuestionExamplePlaceholder(set questionSet, stimulus questionStimulus, media entryMedia) bool {
	return set.ID == "mybank-t01-q032-034" && set.Source.Collection == "mybank" && set.Source.Test != nil && *set.Source.Test == 1 &&
		stimulus.Type == "audio" && media.Path == "media/t01-032.mp3" && media.MediaType == "audio/mpeg" &&
		media.SHA256 == strings.Repeat("0", 64)
}

func saveQuestionSet(ctx context.Context, db *pgxpool.Pool, raw []byte, mediaRoot string) error {
	set, err := validateQuestionSet(raw, mediaRoot)
	if err != nil {
		return err
	}
	var stimuli []byte
	if len(set.Stimuli) != 0 {
		stimuli = set.Stimuli
	}
	var tags []string
	if set.Tags != nil {
		tags = *set.Tags
	}
	testKey := 0
	if set.Source.Test != nil {
		testKey = *set.Source.Test
	}
	return pgx.BeginFunc(ctx, db, func(tx pgx.Tx) error {
		if _, err := tx.Exec(ctx, `DELETE FROM questions WHERE set_id = $1`, set.ID); err != nil {
			return err
		}
		_, err := tx.Exec(ctx, `
			INSERT INTO question_sets (id, exam, part, collection, test, license, options_hidden, stimuli, tags)
			VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9)
			ON CONFLICT (id) DO UPDATE SET exam = EXCLUDED.exam, part = EXCLUDED.part,
				collection = EXCLUDED.collection, test = EXCLUDED.test, license = EXCLUDED.license,
				options_hidden = EXCLUDED.options_hidden, stimuli = EXCLUDED.stimuli, tags = EXCLUDED.tags`,
			set.ID, set.Exam, set.Part, set.Source.Collection, set.Source.Test, set.Source.License,
			set.OptionsHidden, stimuli, tags)
		if err != nil {
			return err
		}
		for position, item := range set.Questions {
			prompt, err := optionalJSON(item.Prompt)
			if err != nil {
				return err
			}
			options, err := json.Marshal(item.Options)
			if err != nil {
				return err
			}
			var answer string
			if len(item.Answer) != 0 {
				answer = item.Answer[0]
			}
			_, err = tx.Exec(ctx, `
				INSERT INTO questions (set_id, collection, test_key, position, number, type, prompt, options, answer, explanation)
				VALUES ($1, $2, $3, $4, $5, $6, $7, $8, $9, $10)`,
				set.ID, set.Source.Collection, testKey, position, item.Number, item.Type,
				prompt, options, answer, item.Explanation)
			if err != nil {
				return err
			}
		}
		return nil
	})
}

func optionalJSON(value any) ([]byte, error) {
	if value == nil {
		return nil, nil
	}
	data, err := json.Marshal(value)
	if err != nil {
		return nil, err
	}
	return data, nil
}

func readQuestionSet(ctx context.Context, db *pgxpool.Pool, id string) (questionSet, error) {
	var set questionSet
	var optionsHidden *bool
	var stimuli []byte
	var tags []string
	var test *int
	var license *string
	err := db.QueryRow(ctx, `
		SELECT id, exam, part, collection, test, license, options_hidden, stimuli, tags
		FROM question_sets WHERE id = $1`, id).Scan(
		&set.ID, &set.Exam, &set.Part, &set.Source.Collection, &test, &license,
		&optionsHidden, &stimuli, &tags)
	if err != nil {
		return questionSet{}, err
	}
	set.SchemaVersion, set.OptionsHidden = 2, optionsHidden
	set.Source.Test, set.Source.License = test, license
	set.Stimuli, set.Tags = stimuli, nil
	if tags != nil {
		set.Tags = &tags
	}
	rows, err := db.Query(ctx, `
		SELECT number, type, prompt, options, answer, explanation
		FROM questions WHERE set_id = $1 ORDER BY position`, id)
	if err != nil {
		return questionSet{}, err
	}
	defer rows.Close()
	for rows.Next() {
		var item question
		var prompt, options []byte
		var answer string
		if err := rows.Scan(&item.Number, &item.Type, &prompt, &options, &answer, &item.Explanation); err != nil {
			return questionSet{}, err
		}
		if prompt != nil {
			if err := json.Unmarshal(prompt, &item.Prompt); err != nil {
				return questionSet{}, err
			}
		}
		if err := json.Unmarshal(options, &item.Options); err != nil {
			return questionSet{}, err
		}
		item.Answer = []string{answer}
		set.Questions = append(set.Questions, item)
	}
	if err := rows.Err(); err != nil {
		return questionSet{}, err
	}
	return set, nil
}
