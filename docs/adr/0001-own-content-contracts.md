# Own JSON contracts instead of an interchange standard

We define our own versioned JSON contracts for question sets and vocabulary entries ([docs/contracts](../contracts/README.md)) and do not store content as QTI, Moodle XML, H5P or Anki packages. QTI is the closest standard but is XML and far larger than a TOEIC question bank needs. We borrow its shared-stimulus idea, which is why the unit of question content is a set and not a single question. Anki packages are an import source only.

## Consequences

Exchanging content with other systems needs a converter.
