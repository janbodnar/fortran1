# Requirements and acceptance tests

[Specification](../fortran1-spec.md) · [Batch plan](../batches.md)

T-EVID, T-CARD, T-PARSE, T-FIX, T-SUM, T-CTRL, T-ARRAY, T-FLOAT, T-IO,
T-FUNC, T-DECK and T-RELEASE passed. Retain these IDs as tests are added.
Link each row to concrete test names, source pages or decision IDs and
verification results. Mark historical expectations and Linux conventions
separately in each group.

| Batch | Requirement | Test group | Coverage | Status |
| --- | --- | --- | --- | --- |
| 1 | R-EVID | T-EVID | Sources, grammar, amendments and examples reviewed against each other | Passed |
| 2 | R-CARD | T-CARD | Physical card fields, continuation positions, host line endings and lexical blank handling | Passed |
| 3 | R-PARSE | T-PARSE | Grammar, DO ambiguity and ranges, labels, modes, positions and last executable statement | Passed |
| 4 | R-FIX | T-FIX | Fixed-point boundaries, division, overflow, assignment, DO index state, and failed writes | Passed |
| 4 | R-SUM | T-SUM | SUM-01 intermediate sums, record bytes, visible line, stdout, stderr and status | Passed |
| 5 | R-CTRL | T-CTRL | Arithmetic IF, direct GO TO, nested DO, terminal sequencing, exit and return, and index state | Passed |
| 6 | R-ARRAY | T-ARRAY | Array layout, restricted subscripts, dimensions and bounds | Passed |
| 7 | R-FLOAT | T-FLOAT | Both modes, assignment conversions, rounding and exponent rules | Passed |
| 8 | R-IO | T-IO | READ, PRINT, array transfer, carriage control and format termination | Passed |
| 9 | R-FUNC | T-FUNC | Built-in and tape signatures, statement-function binding, call scope and numeric results | Passed |
| 10 | R-DECK | T-DECK | Historical transcriptions and adaptations, independent output, repeat runs and failures | Passed |
| 11 | R-RELEASE | T-RELEASE | Fresh build, documented command examples and coverage audit | Passed |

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
and prints `20 20 20 2d 31 38 0a`. The [CLI deck tests](../cmd/fortran1/deck_test.go) check stdout, stderr and
status. [CLI error tests](../cmd/fortran1/main_test.go) cover missing paths
and usage errors.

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

## Batch 6 checks

[Syntax tests](../internal/syntax/array_test.go) cover declaration order,
rank, the restricted subscript grammar, dimension products, cumulative
allocation and non-executable labels.
[Interpreter tests](../internal/interpreter/array_test.go) verify physical
slice offsets for a 2×3×4 array, per-axis bounds, widened subscript
arithmetic, undefined elements and the subscript index after normal and
transfer exits. See D-ARRAY and D-DO for the host checks.

ARR-01 prints elements (1,1), (2,3) and (1,3) of a 2×3 matrix initialized
with 10×column + row. It produced `20 20 31 31 0a 20 20 33 32 0a 20 20 33 31 0a`
with empty stderr and status 0. SUM-01, NEG-01 and CTRL-01 also matched
their fixtures byte for byte with empty stderr and status 0.

```sh
go test -count=1 -timeout=30s ./...
go vet ./...
go build -o ./fortran1 ./cmd/fortran1
check_dir=$(mktemp -d)
for deck in sum negative-sum control arrays; do
    ./fortran1 run "testdata/original/$deck.deck" > "$check_dir/$deck.stdout" 2> "$check_dir/$deck.stderr" &&
        cmp "testdata/original/$deck.stdout" "$check_dir/$deck.stdout" &&
        test ! -s "$check_dir/$deck.stderr" || exit 1
done
git diff --check
```

## Batch 7 checks

[Numeric tests](../internal/float704/float_test.go) cover decimal rounding
without an intermediate binary64 rounding, even and odd ties, the
normalized endpoints, underflow, overflow on rounding carry, zero, and
division by zero. A separate exact rational calculation of 1.1⁴ gave
49127043/33554432 for a literal exponent and 98254087/67108864 for a
variable exponent after rounding each multiply. The floating-exponent
test compares against √2 within one 704 unit in the last place.

[Syntax tests](../internal/syntax/floating_test.go) cover numeric spelling,
mode errors, powers, and fixed-only DO parameters and I-format items.
[Interpreter tests](../internal/interpreter/floating_test.go) cover
both assignment conversions, floating arrays and IF, exponent classes,
truncation near the fixed endpoints, and runtime failure positions.

FLOAT-01 exercises the three IF branches and printed
`20 20 20 20 36 0a 20 20 20 2d 33 0a 20 20 20 20 37 0a`.
All five checked decks matched their stdout fixtures with empty stderr
and status 0. The comparison uses the documented host model.

```sh
go test -count=1 -timeout=30s ./...
go vet ./...
go build -o ./fortran1 ./cmd/fortran1
check_dir=$(mktemp -d)
trap 'rm -rf "$check_dir"' EXIT
for deck in sum negative-sum control arrays floating; do
    ./fortran1 run "testdata/original/$deck.deck" > "$check_dir/$deck.stdout" 2> "$check_dir/$deck.stderr" &&
        cmp "testdata/original/$deck.stdout" "$check_dir/$deck.stdout" &&
        test ! -s "$check_dir/$deck.stderr" || exit 1
done
git diff --check
```

## Batch 8 checks

[Syntax checks](../internal/syntax/io_test.go) cover counted Hollerith,
precision, group limits, format references, and writes to active DO
controls. [Interpreter checks](../internal/interpreter/io_test.go)
cover signed/modulo integer input, decimal placement, exponent
spelling, scale and rounding, data EOF and reader failures. They
also check 72 data columns, 120 printer columns, preservation of a
carriage-control character, formatted record write failures, and output
emitted before an error. Reversion resumes at the last group, stops if
that section cannot consume a remaining list item, and handles slash
and list exhaustion. READ and PRINT share Hollerith replacements within
a run. Whole-array order and explicit nested implied DO order are checked
against the manual and Addendum IX.

IO-01 reads two cards and writes three printer records. The
[CLI deck test](../cmd/fortran1/deck_test.go) verifies exact bytes, empty stderr
and status 0. The five earlier fixtures also matched their expected stdout.

```sh
go test -count=1 -timeout=30s ./...
go vet ./...
go build -o ./fortran1 ./cmd/fortran1
check_dir=$(mktemp -d)
trap 'rm -rf "$check_dir"' EXIT
for deck in sum negative-sum control arrays floating formatted; do
    data=/dev/null
    if [ "$deck" = formatted ]; then data=testdata/original/formatted.data; fi
    ./fortran1 run "testdata/original/$deck.deck" < "$data" > "$check_dir/$deck.stdout" 2> "$check_dir/$deck.stderr" &&
        cmp "testdata/original/$deck.stdout" "$check_dir/$deck.stdout" &&
        test ! -s "$check_dir/$deck.stderr" || exit 1
done
git diff --check
```

## Batch 9 checks

The [IBM built-in table scan](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=15)
confirms the extrema variants ending in 0F and 1F and the minimum of two
arguments. Addendum III supplies the four additional names.
The [April shipment letter](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Backus_to_Greenstadt-1957_04_24.pdf#page=2)
identifies SQRTF as CL SQR3. D-FUNC and D-LIB document the host choices
where executable 704 behavior is unverified.

[Binding tests](../internal/syntax/function_test.go) cover arity, modes,
seven-character names, variable conflicts, unavailable routines, definition
order, and non-executable labels. [Runtime tests](../internal/interpreter/function_test.go)
cover all 18 built-ins, SQRTF, signed remainders, out-of-range conversions,
dummy and free-variable scope, and subscripted actual arguments.

The [CLI deck test](../cmd/fortran1/deck_test.go) compares FUNC-01A against an
independent decimal substitution result. The width-twelve record contains
four spaces, `108.2714`, and LF. The CLI exited 0 with empty stderr. All
six earlier CLI fixtures also matched their expected stdout.

```sh
go test -count=1 -timeout=30s ./...
go vet ./...
go build -o ./fortran1 ./cmd/fortran1
check_dir=$(mktemp -d)
trap 'rm -rf "$check_dir"' EXIT
./fortran1 run testdata/adapted/gxxf.deck > "$check_dir/gxxf.stdout" 2> "$check_dir/gxxf.stderr" &&
    cmp testdata/adapted/gxxf.stdout "$check_dir/gxxf.stdout" &&
    test ! -s "$check_dir/gxxf.stderr"
git diff --check
```

## Batch 10 checks

The [deck inventory](../testdata/examples.md) records the source listing,
input cards, changes, and independent derivation for each adaptation.
MAX-01A matches the October 1956 manual’s carriage-control and print-wheel
layout. SYM-01A produces the ordered triples described by the original tape
algorithm. FUNC-01A retains the two April 1957 primer formulas and matches
their numerical result after substitution. The available IBM sources
describe the listings and output layout. The expected records in this
repository are derived from those sources and the supplied test inputs.

[CLI deck tests](../cmd/fortran1/deck_test.go) cover all ten runnable
fixtures with exact stdout, empty stderr and exit 0. The suite also checks
positioned diagnostics from the two unadapted historical inputs and the
two [negative decks](../testdata/negative). A missing branch label
prevents an earlier PRINT from running. A bad subscript during execution
preserves the record already printed. Additional tests cover failed
data and printer streams, invalid numeric input, and EOF partway
through MAX-01A. The same CLI process reruns MAX-01A after those data
errors, including a different input that gives 12.50, then reproduces
the original output. The built executable also returned status 1 for
data EOF, an output redirected to `/dev/full`, and a closed stdout pipe.

The ZetCode comparison used the article’s FORTRAN 66 and Fortran 2018
sources with GNU Fortran 13.2.0. Their stdout and the visible 704 columns
matched byte for byte. The modern compiler is needed only for repeating
that comparison. [ZetCode source and published output](https://zetcode.com/fortran/standards/)

Run the executable against all successful fixtures with these commands.

```sh
go test -count=1 -timeout=30s ./...
go vet ./...
check_dir=$(mktemp -d)
trap 'rm -rf "$check_dir"' EXIT
go build -o "$check_dir/fortran1" ./cmd/fortran1
for source in testdata/original/*.deck testdata/adapted/*.deck; do
    stem=${source%.deck}
    data=/dev/null
    if [ -f "$stem.data" ]; then data=$stem.data; fi
    "$check_dir/fortran1" run "$source" < "$data" > "$check_dir/actual" 2> "$check_dir/stderr" &&
        cmp "$stem.stdout" "$check_dir/actual" &&
        test ! -s "$check_dir/stderr" || exit 1
done
git diff --check
```

## Batch 11 checks

Run these commands from the repository root in a fresh checkout. The Go
tests exercise the CLI entry point and the underlying interpreter. The
loop runs a newly built executable against every runnable deck and checks
successful exit, exact stdout and empty stderr. The temporary directory
holds the executable and captured output.

```sh
(
    set -eu
    go test -count=1 -timeout=30s ./...
    go vet ./...
    check_dir=$(mktemp -d)
    trap 'rm -rf "$check_dir"' EXIT
    go build -o "$check_dir/fortran1" ./cmd/fortran1
    for source in testdata/original/*.deck testdata/adapted/*.deck; do
        stem=${source%.deck}
        data=/dev/null
        if [ -f "$stem.data" ]; then data=$stem.data; fi
        "$check_dir/fortran1" run "$source" < "$data" > "$check_dir/stdout" 2> "$check_dir/stderr"
        cmp "$stem.stdout" "$check_dir/stdout"
        test ! -s "$check_dir/stderr"
    done
)
```

The [README examples](../README.md#build-and-run) show exact logical stdout
for SUM-01, IO-01 and ZET-01, including the first carriage-control byte and
all padding. Their expected records are kept in the [deck inventory](../testdata/examples.md).
The [Batch 10 checks](#batch-10-checks) record the comparison with the
published FORTRAN 66 and Fortran 2018 examples.

| Release claim | Evidence or decision | Representative checks |
| --- | --- | --- |
| Source card fields, continuation limit, lexical blanks, positions, pre-execution label resolution | M PDF 9–12 and 51, D-CARD | T-CARD `TestCardAssembly`, `TestContinuationLimit`, `TestHollerith` and `TestBadCards`. T-PARSE `TestLabelAndRangeFailures`. T-DECK `TestRejectedDecks` |
| Arithmetic, powers, and both assignment conversions | M PDF 11–12 and 16–18, A IV and XII, H PDF 8, D-FIX and D-FLOAT | T-FIX `TestFixedArithmetic`. T-FLOAT `TestPowerClassesInSource`, `TestDecimalRoundsDirectly`, `TestRangeAndPrimitiveRounding`, and `TestFloatingAssignmentLimits` |
| Arithmetic IF, direct GO TO, CONTINUE, bare STOP, and DO with variable parameters and shared terminals | M PDF 19–25, A V and VII–VIII, D-DO, D-HALT and D-TRANSFER | T-CTRL `TestArithmeticIfAndDirectGoTo`, `TestDOParametersAndTerminals`, and `TestControlRuntimeFailures`. T-FIX `TestLoopBoundariesAndStop` |
| DIMENSION, indexed storage, both numeric modes, and bounds | M PDF 12–13 and 37, D-ARRAY | T-ARRAY `TestDimensionLayout`, `TestDimensionAndSubscriptFailures`, `TestArrayStorageOrder`, and `TestArrayRuntimeFailures`. T-FLOAT `TestFloatingDeck` |
| READ and PRINT lists, FORMAT fields and groups, scaling, reversion, and carriage control | M PDF 26–31, A IX and corrected X, D-PRINT, D-FORMAT, D-DATA and D-DECIMAL | T-IO `TestFormatFields`, `TestIOBindingFailures`, `TestFormattedTransfers`, `TestFormattedTransferFailures`, and `TestFormattedRecordBoundaries` |
| Eighteen built-ins, statement functions, and SQRTF | M PDF 14–15, A II–III, P2 PDF 14–15, L PDF 2, D-FUNC and D-LIB | T-FUNC `TestFunctionBindingFailures`, `TestInstalledFunctionResults`, `TestStatementFunctionScope`, and `TestFunctionRuntimeFailures` |
| CLI exit status and streams, record preservation on failure, and fresh state per run | D-CLI, D-PRINT and D-HALT | T-DECK `TestDeckAcceptance`, `TestRejectedDecks`, `TestDeckRepeatedRuns`, and `TestDeckStreamFailures`. `TestCLIErrors` in [CLI error tests](../cmd/fortran1/main_test.go) |

See the [statement inventory](../CONFORMANCE.md#statement-inventory) for
deferred features, [evidence limits](../CONFORMANCE.md#evidence-limits) for
remaining historical uncertainties, and [excluded historical material](../testdata/examples.md#excluded-historical-material)
for the decks and records outside the successful comparisons.

T-RELEASE passed on Linux amd64 with Go 1.27.0 in a fresh local checkout
with the Batch 11 patch applied. The built executable matched all ten
stdout fixtures byte for byte and reproduced the three README transcripts.
Unit tests, vet and `go test -race -count=1 -timeout=40s ./...` passed.
The release commands also passed in a fresh checkout with Go 1.22.12,
including the unit tests, vet and all ten stdout fixture comparisons.
Local documentation links and the coverage table’s named tests resolved.
The compiled executable returned the expected diagnostics, exit codes and
stdout for missing labels, bad subscripts, data EOF and incorrect CLI usage.
