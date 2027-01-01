# Study progress is stored apart from content

Content records are shared and re-importable; study progress belongs to one learner. Progress is therefore kept per (user, entry, card type), never inside a content record, so one entry can be studied both by recognition and by typing, and re-importing content does not reset anyone's schedule.

## Considered Options

The current `words` table holds content and FSRS state in one row, one card per word. It cannot express two card types or shared content, and has to be split when the contracts are implemented. Existing words and review logs must be migrated, not dropped.
