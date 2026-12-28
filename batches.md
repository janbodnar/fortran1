# FORTRAN I (1957) interpreter work batches

Follow the [implementation specification](fortran1-spec.md) and
[original brief](preliminary.md). Work through one batch at a time.
A star marks a recommended independent review. Batch 4 is the first
runnable Linux release candidate for the summation example.

| Batch | Topic | Finished |
| --- | --- | --- |
| 1 | Sources, grammar and decisions ★ | Yes |
| 2 | Go project, card reader and lexer | Yes |
| 3 | Parser, syntax tree and label resolution ★ | Yes |
| 4 | Fixed-point execution and minimal printer runtime ★ | Yes |
| 5 | Arithmetic IF, GO TO and DO semantics | Yes |
| 6 | Arrays, DIMENSION and storage layout | Yes |
| 7 | Floating-point arithmetic and conversions ★ | Yes |
| 8 | Formatted input and expanded output | Yes |
| 9 | Built-ins, statement functions and library routines | Yes |
| 10 | Historical programs and acceptance tests | Yes |
| 11 | Documentation and conformance audit ★ | Yes |

## Common preamble

> Implement only the assigned batch using the current repository and the
> linked specification. Check the [evidence register](CONFORMANCE.md) and
> [host decisions](COMPATIBILITY.md). Record conflicts and continue independent
> work. Keep historical transcriptions, adaptations and original decks distinct.
>
> Update the [acceptance matrix](docs/requirements.md) and
> [deck inventory](testdata/examples.md). Run `go test -count=1 ./...` for
> each code batch. From Batch 4 also build the CLI and rerun SUM-01. Report
> files changed, exact commands, observed results, gaps and new decisions.
> Mark the batch finished only after its checks pass.

## Batch 1 — Sources, grammar and decisions ★

**Input** · §§1–7 and the preliminary note.

**Deliverables** · Reconcile the manual, addenda, primer and dated evidence. Expand the source register, statement inventory, first grammar and example list. Decide fixed-point behavior before coding and identify the floating-point fidelity target. Check the proposed stdout bytes. Record April applicability for functions or an explicit evidence gap.

**Done when** · Each first-milestone rule has a source or a reasoned host decision. Review SUM-01 card by card and verify the proposed bytes independently. List unresolved later features with their owning batch.

**Verification** · T-EVID passed. See the [Batch 1 checks](docs/requirements.md#batch-1-checks).

## Batch 2 — Go project, card reader and lexer

**Input** · §§2–3 and reviewed card decisions.

**Deliverables** · Create the Go module, positioned diagnostics and card reader. Write card tests first. Assemble statements with a character-to-card map. Preserve counted text and defer ambiguous keyword recognition until enough context exists.

**Done when** · Check column boundaries, comments, sequence fields, continuation limits, significant blanks, short cards, CRLF and bad input. Errors on a continuation point to the original card and column.

**Verification** · T-CARD passed. See the [Batch 2 checks](docs/requirements.md#batch-2-checks).

## Batch 3 — Parser, syntax tree and label resolution ★

**Input** · §§2–3 and Batch 2 statements.

**Deliverables** · Parse the initial grammar and integer formats. Resolve symbols, label kinds, DO ranges and forward references. Produce a positioned instruction sequence and separate format table.

**Done when** · SUM-01 parses and binds. A legal assignment beginning with DO remains an assignment. Duplicate, absent and wrong-kind labels fail before execution. Check the last executable statement independently of trailing formats.

**Verification** · T-PARSE passed. See the [Batch 3 checks](docs/requirements.md#batch-3-checks).

## Batch 4 — Fixed-point execution and minimal printer runtime ★

**Input** · §§2–5 and SUM-01.

**Deliverables** · Implement fixed-point evaluation, assignment, initial DO through CONTINUE, STOP, and single-field integer PRINT. Connect the Go core to the Linux CLI. Keep formatting, record writing and diagnostics separate.

**Done when** · Verify all five partial sums and the exact stdout, stderr and status in §4. Exercise a second deck with different bounds, field padding, sign, narrow fields, arithmetic boundaries, division and failed writes.

**Verification** · T-FIX and T-SUM passed. See the [Batch 4 checks](docs/requirements.md#batch-4-checks).

**GitHub publication** · After Batch 4 passes, add the build and summation
commands and expected output to the README. Verify them from a clean checkout,
then publish the repository to GitHub.

## Batch 5 — Arithmetic IF, GO TO and DO semantics

**Input** · §5 and control amendments V–VIII and XIII.

**Deliverables** · Implement three-way IF, direct GO TO and the documented DO forms covering variable bounds, increments, terminal restrictions, nesting and transfers. Record the disposition of computed GO TO, ASSIGN, assigned GO TO and numbered STOP from the example inventory.

**Done when** · Test each branch, forward and backward jumps, shared terminals, crossing ranges, legal exit and return, illegal entry and normal completion. Record post-loop index expectations for Batch 6.

**Verification** · T-CTRL passed. See the [Batch 5 checks](docs/requirements.md#batch-5-checks).

## Batch 6 — Arrays, DIMENSION and storage layout

**Input** · §6 and Batch 5 index rules.

**Deliverables** · Implement ordered declarations, one-based indexing, one to three dimensions, restricted subscript forms and checked layout. Start with fixed-point elements and expose traversal for formatted I/O.

**Done when** · Test asymmetric arrays, first-index-fastest storage, bounds, dimension products, use before declaration, rejected general expressions and post-loop subscript use.

**Verification** · T-ARRAY passed. See the [Batch 6 checks](docs/requirements.md#batch-6-checks).

## Batch 7 — Floating-point arithmetic and conversions ★

**Input** · §5 and D-FLOAT.

**Deliverables** · Finalize the numerical model before selecting the Go representation. Add floating constants, scalar and array operations, expression modes, assignment conversions, exponents and floating arithmetic IF.

**Done when** · Verify cited boundary cases, conversion order, rounding, overflow, underflow, zero and mixed-mode errors. Record tolerances and numerical departures for each approximation.

**Verification** · T-FLOAT passed. See the [Batch 7 checks](docs/requirements.md#batch-7-checks).

## Batch 8 — Formatted input and expanded output

**Input** · §6, D-FORMAT and selected data decks.

**Deliverables** · Add READ using a separate data stream. Expand formats and lists according to the inventory. Reconcile array transfer order and apply the final correction to addendum X.

**Done when** · Verify field boundaries, significant Hollerith blanks, trailing text, list exhaustion, format reversion, multi-record input, data EOF and write failures. Compare whole-array transfer with explicit element order.

**Verification** · T-IO.

## Batch 9 — Built-ins, statement functions and library routines

**Input** · §7 and Batch 1 release findings.

**Deliverables** · Implement the 14 baseline functions, the four addenda functions and statement functions. Check unresolved runtime details against the evidence register. Add individual master-tape routines required by selected examples.

**Done when** · Test every supported signature, wrong counts and modes, signed remainders, extrema, name collisions and unavailable routines. Check definition order, dummy scope and current free-variable values for statement functions. Print a computed function result through the CLI.

**Verification** · T-FUNC.

## Batch 10 — Historical programs and acceptance tests

**Input** · §8 and the deck inventory.

**Deliverables** · Run selected historical, adapted and original decks with their data through the CLI. Preserve original sources and explain every adaptation. Derive expected results independently of interpreter output.

**Done when** · Every runnable entry has a passing test and recorded output evidence. Compare available historical listings and printer records. Exercise negative decks and repeated runs. Explain each exclusion.

**Verification** · T-DECK.

## Batch 11 — Documentation and conformance audit ★

**Input** · §8 and all completed batch reports.

**Deliverables** · Write the README, build and run examples, supported subset, host conventions and numerical limitations. Reconcile evidence, decisions, test coverage and tutorial transcripts.

**Done when** · In a clean checkout run the verification commands below and reproduce the tutorial transcripts. Each claimed feature has a test. List deferred statements, hardware behavior, excluded decks and remaining uncertainties.

**Verification** · T-RELEASE passed. See the [Batch 11 checks](docs/requirements.md#batch-11-checks).

## Linux verification from Batch 4

Display the SUM-01 printer record as hexadecimal to make the leading spaces
and terminating LF visible. The [CLI test](cmd/fortran1/deck_test.go) checks
the expected bytes, empty stderr and exit status zero.

```sh
go test -count=1 ./...
go vet ./...
go build -o ./fortran1 ./cmd/fortran1
./fortran1 run testdata/original/sum.deck | od -An -tx1
```

The expected bytes are `20 20 20 31 35 0a`.
