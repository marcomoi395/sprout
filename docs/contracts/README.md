# Content contracts

These contracts are binding. Any feature that imports, stores, serves or exports learning content must follow them. Terms are defined in [GLOSSARY.md](../../GLOSSARY.md).

| Content | Current version | Schema | Example |
|---|---|---|---|
| **Question set** | 2 | [question.v2.schema.json](question.v2.schema.json) | [example](examples/question.v2.json) |
| **Entry** | 1 | [vocabulary.v1.schema.json](vocabulary.v1.schema.json) | [example](examples/vocabulary.v1.json) |

The schema is the source of truth for the shape of a record. This file holds only what the schema cannot express. The zero hashes in the examples are placeholders.

Question version 1 was a draft and was never used. The decision to keep our own contracts is in [ADR 0001](../adr/0001-own-content-contracts.md).

## Changing a contract

- A new **optional** field, or a new allowed value (an exam, a question type, a part of speech), stays in the same version: edit the schema, the example and this file together. Because schemas reject unknown fields, update the schema before producing data that uses the new field.
- Removing or renaming a field, changing its meaning or type, making a field required, or tightening a rule needs a new version: add a new schema file and `schemaVersion`. Keep the old schema file unchanged.
- Data in an old version is either migrated or still readable. It is never silently dropped or reinterpreted.

## Rules for every record

- `id` is unique within its contract and never changes. Importing the same `id` again updates the content and keeps study progress.
- `translation` and `explanation` are Vietnamese.
- Media is a local file: `path` is relative to the media root, `mediaType` comes from the file's content (not its extension), and `sha256` is the hash of the file.
- Content never contains study progress ([ADR 0002](../adr/0002-progress-outside-content.md)).
- Record where content came from in `source`. Publish only content whose license allows it.
- Validate against the schema and the rules below before saving. Reject a record that fails. Do not repair it silently.

## Question sets

- Every `answer` is the `id` of one of that question's options. Option ids are unique and in order from `A`.
- A question `number` appears once per `collection` and `test`. A full test has 200.
- Numbers and set sizes per part:

| Part | Numbers | Questions per set |
|---|---|---|
| 1 | 1–6 | 1 |
| 2 | 7–31 | 1 |
| 3 | 32–70 | 3 |
| 4 | 71–100 | 3 |
| 5 | 101–130 | 1 |
| 6 | 131–146 | 4 |
| 7 | 147–200 | 2 to 5 |

- A blank is written `{{number}}`, for example `{{131}}`.
- `prompt` is omitted where the test prints none (Parts 1 and 6).
- `evidenceFor` lists question numbers from the same set.
- When `optionsHidden` is true, do not show option or prompt text before the learner answers.
- An `image` stimulus may hold more than one document. `text` on it is optional.

## Vocabulary entries

- One entry is one meaning of a term. Different meanings are separate entries with the same `term`.
- Each entry has two card types, both derived from it and never stored in it:
  - **Recognition:** show `term`, recall `translation`.
  - **Typing:** show `translation`, type `term`.
- The typing hint is derived from `term`: first character, one `_` for each character in between (spaces included), last character. `take part in` gives `t__________n`.
- Omit a field that has no value. `audio` and `image` may also be `null`.

## Mapping from the current `words` table

| Column | Contract field |
|---|---|
| `term` | `term` |
| `meaning` | `translation` |
| `example` | `examples[0].text` (omit `examples` when empty) |

The table does not yet follow this contract: it mixes content with progress and has one card per word.

## Known defects in the source decks

An importer must fix or reject these. The source files stay unchanged.

**ETS 2024 questions**
- Test 4, questions 143–146: the answer field says `ADBA`; the explanations and the grammar give `ABDA`.
- Test 2, question 49: option D is missing.
- All images are named `.jpg` but are WebP.
- Speaker labels `W-Anh` and `M-Gn` look like typos.

**600 Toeic vocabulary**
- `action` carries the IPA and meaning of `acting`.
- `acquire` has an unrelated example sentence.
- `be ready for` has a download error message instead of audio.
- Parts of speech are inconsistent (`V`, `N`, `Adj`, `vnadj`, `nv`, `Nv`, `phó`, empty).
- `smooth` appears twice with nearly the same meaning.

Meanings, IPA and examples have not been reviewed beyond these.

## Not decided

- **Vocabulary images.** The 600 Toeic deck links to images on `study4.com`. All 390 distinct links answered on 2027-01-01. The site's [terms](https://study4.com/terms/) appear to allow only a temporary copy for personal, non-commercial viewing, so copying them likely needs written permission. The contract accepts only local media, so leave `image` empty for this deck until this is decided.
- **Spaced repetition for questions.** Only vocabulary has card types so far.
- **Checking typed answers** (letter case, extra spaces, spelling variants).
