# Shared and private entries use nullable ownership

An entry with no `owner_id` is shared with every learner. An entry with an `owner_id` is private to that learner. This is storage metadata and is not part of the vocabulary contract.

Content updates target shared entries only. Learners may create and delete their own private entries, but cannot change or delete shared entries. Progress remains per (user, entry, card type), so each learner studies shared content on an independent schedule.
