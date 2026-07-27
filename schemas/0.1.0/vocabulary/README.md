# Core vocabularies

Machine-readable token lists for the open SUPEREC vocabularies. Each file names
one vocabulary, the specification version it belongs to, and the sorted core
tokens writers SHOULD use for interoperability.

Core vocabularies are **open**: a document may use any well-formed token and
remains valid. Tokens outside these lists are inert data — readers must not
fail on them, and the `superec validate --advisory` command and the SDK
`VocabularyAdvisories` function report them as advisory notices so writers can
align deliberately.

Rules for this directory:

- Files follow the same immutability contract as the enclosing schema
  directory: after a specification release, a released list may only gain
  tokens, never rename or remove one. Retiring a token requires a new
  specification version.
- `tokens` is sorted, duplicate-free, and every entry satisfies the
  specification's semantic-token grammar.
- The Go reference SDK mirrors these lists in `vocabulary.go`; a unit test
  fails if the two drift apart.
