# Requirements and acceptance tests

[Specification](../fortran1-spec.md) · [Batch plan](../batches.md)

T-EVID, T-CARD, T-PARSE, T-FIX, T-SUM and T-CTRL passed. Retain these IDs as tests are added. Link each row
to concrete test names, source pages or decision IDs and verification results.
Mark historical expectations and Linux conventions separately in each group.

| Batch | Requirement | Test group | Coverage | Status |
| --- | --- | --- | --- | --- |
| 1 | R-EVID | T-EVID | Sources, grammar, amendments and examples reviewed against each other | Passed |
| 2 | R-CARD | T-CARD | Physical card fields, continuation positions, host line endings and lexical blank handling | Passed |
| 3 | R-PARSE | T-PARSE | Grammar, DO ambiguity and ranges, labels, modes, positions and last executable statement | Passed |
| 4 | R-FIX | T-FIX | Fixed-point boundaries, division, overflow, assignment, DO index state, and failed writes | Passed |
| 4 | R-SUM | T-SUM | SUM-01 intermediate sums, record bytes, visible line, stdout, stderr and status | Passed |
| 5 | R-CTRL | T-CTRL | Arithmetic IF, direct GO TO, nested DO, terminal sequencing, exit and return, and index state | Passed |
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

Observed `20 20 20 31 35 0a`. The interpreter observations are in the Batch 4 checks.

## Batch 2 checks

[Source tests](../internal/source/source_test.go) cover card columns, statement
labels, continuation marks and the ten-card limit, retained source positions,
and Appendix A characters. The Hollerith tests cover punctuation and significant
blanks inside counted fields, including physical padding and a continuation.
The keyword-prefix test gives the parser both the DO form and the assignment
form without classifying either in the lexer. [IBM reference manual,
source cards](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=9)
· [Hollerith fields](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=30)
· [Appendix A](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=51)

The D-CARD tests cover LF, CRLF, unterminated and short cards, printable ASCII,
ignored fields, malformed labels, orphan and excess continuations, overlong
cards, and original card and column numbers in diagnostics. A failing reader
checks the host I/O category and preservation of the underlying error.
The SUM-01 source test checks all seven normalized statements and both labels.

```sh
go test -count=1 ./...
go vet ./...
git diff --check
```

All three commands passed. Hollerith format execution is scheduled for Batch 8.

## Batch 3 checks

The [parser tests](../internal/syntax/parser_test.go) check the fixed-point
expression tree, numeric and name limits, unary sign placement, and
diagnostic positions on continuation cards. A spelling such as `DO10I=1`
parses as an assignment. Its destination is a floating-point variable, so
the initial fixed-point subset rejects it during binding. With a comma
between the bounds, `DO10I=1,5` parses as a loop.

Label checks cover duplicate, absent, and wrong-kind references. Loop checks
cover the forward CONTINUE terminal, the executable first statement, bound
ordering, disjoint ranges, and assignment to an active index. The test for
final bare STOP permits trailing FORMAT statements. The executable-first rule
comes from addendum VII. The final STOP requirement and disjoint DO range
restriction reflect the initial subset in §3 and D-DO. [IBM Addenda VII–VIII](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Addenda_to_FORTRAN_Prog_Ref_Manual.pdf#page=4)

`TestSummationProgram` checks six executable instructions, the forward DO
reference to CONTINUE 10, fixed-point variable slots for ISUM and I, and
the PRINT reference to FORMAT 20 with width 5.

```sh
go test -count=1 ./...
go vet ./...
git diff --check
```

All three commands passed.

## Batch 4 checks

[Runtime tests](../internal/interpreter/interpreter_test.go) reproduce partial
sums 1, 3, 6, 10 and 15 by inserting a PRINT before the loop terminal in a
test-only copy of SUM-01. The unchanged deck prints `20 20 20 31 35 0a`.
The NEG-01 deck uses bounds 3 through 6, subtracts each index from zero,
and prints `20 20 20 2d 31 38 0a`. The [CLI tests](../cmd/fortran1/main_test.go)
check stdout, stderr, status, missing paths, and usage errors.

T-FIX checks the D-FIX signed magnitude range and intermediate reduction,
division toward zero and division by zero, and undefined variable reads.
The loop checks include the upper bound 32767, reuse of an index in a later
loop, and the undefined index after normal exit. T-FIX also checks D-FORMAT
field overflow, preservation of earlier output, and D-PRINT write failures
including a short write.

Run the [Linux verification commands](../batches.md#linux-verification-from-batch-4).
The built executable produced the expected bytes for both decks, empty
stderr, and status 0. Redirecting stdout to `/dev/full` and to a closed pipe
each produced a positioned host I/O diagnostic and status 1.

## Batch 5 checks

[Binding tests](../internal/syntax/control_test.go) cover missing and wrong-kind
branch targets, crossing DO ranges, invalid terminals, writes to active
controls, illegal entry, and return across an intervening DO boundary.
[Runtime tests](../internal/interpreter/control_test.go) cover all three
arithmetic IF arms, forward and backward transfers, variable and constant
increments, shared terminals, normal and transfer exits, and resuming a DO
nest after an outside excursion. A possible return is diagnosed if the
actual exit was in a different part or a protected variable was redefined
while outside the nest.

CTRL-01 uses a triangular nest and returns directly to a shared terminal.
The CLI printed `20 20 32 35 0a` with empty stderr and status 0. SUM-01 and
NEG-01 still match their checked printer records byte for byte.

```sh
go test -count=1 ./...
go vet ./...
go build -o ./fortran1 ./cmd/fortran1
./fortran1 run testdata/original/control.deck > control.actual
cmp testdata/original/control.stdout control.actual
git diff --check
```

Batch 6 uses the active or transfer-exit value for a subscript index and
diagnoses a normally completed index until reassignment. See D-DO and
[IBM Addendum XIII](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Addenda_to_FORTRAN_Prog_Ref_Manual.pdf#page=6).
