# Requirements and acceptance tests

[Specification](../fortran1-spec.md) · [Batch plan](../batches.md)

T-EVID passed. Interpreter checks remain planned. Retain these IDs as tests are added. Link each row
to concrete test names, source pages or decision IDs and verification results.
Mark historical expectations and Linux conventions separately in each group.

| Batch | Requirement | Test group | Coverage | Status |
| --- | --- | --- | --- | --- |
| 1 | R-EVID | T-EVID | Sources, grammar, amendments and examples reviewed against each other | Passed |
| 2 | R-CARD | T-CARD | Physical card fields, continuation positions and host line endings | Planned |
| 3 | R-PARSE | T-PARSE | Grammar, DO ambiguity, labels, modes and last executable statement | Planned |
| 4 | R-FIX | T-FIX | Fixed-point boundaries, division, overflow and assignment | Planned |
| 4 | R-SUM | T-SUM | SUM-01 intermediate sums, record bytes, visible line, stdout, stderr and status | Planned |
| 5 | R-CTRL | T-CTRL | Transfers, loop sequencing, termination and index state | Planned |
| 6 | R-ARRAY | T-ARRAY | Array layout, restricted subscripts, dimensions and bounds | Planned |
| 7 | R-FLOAT | T-FLOAT | Both modes, assignment conversions, rounding and exponent rules | Planned |
| 8 | R-IO | T-IO | READ, PRINT, array transfer, carriage control and format termination | Planned |
| 9 | R-FUNC | T-FUNC | Function inventory, dispatch, names, modes, arity and results | Planned |
| 10 | R-DECK | T-DECK | Provenance, independent output comparisons and regression cases | Planned |
| 11 | R-RELEASE | T-RELEASE | Fresh build, documented command examples and coverage audit | Planned |

## Batch 1 checks

Reviewed M PDF 9–18, 22–31, 33, 41–44 and 51–52 for the first subset and
statement inventory. Cross-checked the dated release letter and operator’s
manual, the introductory manual’s statement-function rules and the addenda.
The evidence register lists the later questions and owning batches.

A Python check verified all seven card fields, derived partial sums
1, 3, 6, 10 and 15 and compared the width-five record and LF with the
checked-in fixture. It also checked Markdown file links, 11 sequential
batches, the test-group cross-references and 18 function entries. Verify the
fixture bytes directly with the following command.

```sh
od -An -tx1 testdata/original/sum.stdout
```

Observed `20 20 20 31 35 0a`. T-SUM still needs a Go interpreter run that
also observes stderr and exit status.
