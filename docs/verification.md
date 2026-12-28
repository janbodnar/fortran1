# Verification

The verification groups below connect Go tests and printer-record checks to  
the [specification](specification.md), [IBM source evidence](conformance.md)  
and [Linux compatibility decisions](compatibility.md).  

## Run the checks

Run these commands from the repository root in a fresh checkout. The Go tests  
check the exact printer records, stderr and exit status for all seventeen original  
and adapted decks and for IBM’s unchanged MAX-01. The loop checks that each deck also runs successfully with the built  
executable and produces no diagnostics. It drops the PAUSE messages that  
`console.deck` writes to stderr.  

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
        "$check_dir/fortran1" run --punch "$check_dir/cards" "$source" < "$data" > /dev/null 2> "$check_dir/stderr"
        if grep -v '^PAUSE ' "$check_dir/stderr"; then exit 1; fi
    done
)
```

The Go tests contain the expected printer records, including the first  
carriage-control byte, field padding and line endings.  
[CLI acceptance tests](../cmd/fortran1/deck_test.go)  

The release checks (T-RELEASE) passed on Linux amd64 with Go 1.22.12 and Go  
1.27.0. The race run also passed on Go 1.27.0.  

```sh
go test -race -count=1 -timeout=40s ./...
```

## Historical evidence

The historical evidence check (T-EVID) compares the language rules and  
supported statement inventory with the programmer’s reference manual (M PDF  
9–18, 22–31, 33, 41–44 and 51–52), the dated release letter and operator’s  
manual, the introductory manual’s statement-function rules, and the addenda.  
The conformance register identifies the relevant editions and remaining  
evidence gaps. [Historical evidence](conformance.md)  

## Source cards

[Source tests](../internal/source/source_test.go) cover card columns,  
statement labels, continuation marks and the ten-card limit, retained source  
positions, and Appendix A characters. The Hollerith tests cover punctuation  
and significant blanks inside counted fields, including physical padding and a  
continuation. The keyword-prefix test gives the parser both the DO form and  
the assignment form without classifying either in the lexer.  
[IBM reference manual, source cards](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=9)  
·  
[Hollerith fields](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=30)  
·  
[Appendix A](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=51)  

The D-CARD tests cover LF, CRLF, unterminated and short cards, printable  
ASCII, ignored fields, malformed labels, orphan and excess continuations,  
overlong cards, and original card and column numbers in diagnostics. A failing  
reader checks the host I/O category and preservation of the underlying error.  
The SUM-01 source test checks all seven normalized statements and both labels.  

## Syntax and label binding

The [parser tests](../internal/syntax/parser_test.go) check the fixed-point  
expression tree, numeric and name limits, unary sign placement, and diagnostic  
positions on continuation cards. A spelling such as `DO10I=1` parses as an  
assignment. The comma in `DO10I=1,5` distinguishes the DO form.  

Label checks cover duplicate, absent, and wrong-kind references. Parser tests  
cover forward CONTINUE terminals, executable first statements, bound ordering,  
disjoint ranges, and assignment to an active index. A bare STOP may be  
followed by FORMAT statements. The executable-first rule comes from Addendum  
VII.  
[IBM Addenda VII–VIII](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Addenda_to_FORTRAN_Prog_Ref_Manual.pdf#page=4)  

`TestSummationProgram` checks six executable instructions, the forward DO  
reference to CONTINUE 10, fixed-point variable slots for ISUM and I, and the  
PRINT reference to FORMAT 20 with width 5.  

## Fixed-point arithmetic and summation

The summation tests (T-SUM) reproduce partial sums 1, 3, 6, 10 and 15 by  
inserting a PRINT before the loop terminal in a test-only copy of SUM-01. The  
unchanged deck prints `20 20 20 31 35 0a`.  
[Runtime tests](../internal/interpreter/interpreter_test.go)  

The NEG-01 deck uses bounds 3 through 6, subtracts each index from zero, and  
prints `20 20 20 2d 31 38 0a`. The CLI deck tests check stdout, stderr and  
status. Missing paths and usage errors have separate checks.  
[CLI deck tests](../cmd/fortran1/deck_test.go) ·  
[CLI error tests](../cmd/fortran1/main_test.go)  

T-FIX checks the D-FIX signed magnitude range and intermediate reduction,  
division toward zero and division by zero, and undefined variable reads. The  
loop checks include the upper bound 32767, reuse of an index in a later loop,  
and the undefined index after normal exit. T-FIX also checks D-FORMAT field  
overflow, preservation of earlier output, and D-PRINT write failures including  
a short write.  

The built executable produced the expected bytes for both decks, empty stderr,  
and status 0. Redirecting stdout to `/dev/full` and to a closed pipe each  
produced a positioned host I/O diagnostic and status 1.  

## Control flow

[Binding tests](../internal/syntax/control_test.go) cover missing and  
wrong-kind branch targets, crossing DO ranges, invalid terminals, writes to  
active controls, illegal entry, and return across an intervening DO boundary.  
[Runtime tests](../internal/interpreter/control_test.go) cover all three  
arithmetic IF arms, forward and backward transfers, variable and constant  
increments, shared terminals, normal and transfer exits, and resuming a DO  
nest after an outside excursion. A possible return is diagnosed if the actual  
exit was in a different part or a protected variable was redefined while  
outside the nest.  

The switch tests cover the first and last choices of a computed GO TO, values  
outside its list, ASSIGN followed by an ordinary assignment, a label read as a  
number, an assigned label missing from the list, and addendum VI. The FREQUENCY  
tests cover each accepted statement type, wrong counts and its place in a DO  
range. The numbered STOP tests check the console text and a failed console.  

The console tests cover each sense light and switch, the initial state, SENSE  
LIGHT 0, the reset by a light test, and numbers outside their ranges. They also  
check the order of PAUSE messages and printer records, PAUSE as a DO terminal,  
and a failed console. CLI tests cover `--switch` lists and usage errors.  

The [trigger tests](../internal/interpreter/trigger_test.go) print all three  
triggers after each kind of event, then test them again to show the reset. They  
include the largest and smallest words, both zero divisors, powers, remainder  
functions, statement functions, and two events in one expression. Failure tests  
cover events whose trigger the deck does not test, an event in an arithmetic  
IF, and a read of the variable that an event left undefined.  

CTRL-01 uses a triangular nest and returns directly to a shared terminal. The  
CLI prints `20 20 32 35 0a` with empty stderr and status 0.  

## Arrays

[Syntax tests](../internal/syntax/array_test.go) cover declaration order,  
rank, the restricted subscript grammar, dimension products, cumulative  
allocation and non-executable labels.  
[Interpreter tests](../internal/interpreter/array_test.go) verify physical  
slice offsets for a 2×3×4 array, per-axis bounds, widened subscript  
arithmetic, undefined elements and the subscript index after normal and  
transfer exits. See D-ARRAY and D-DO for the host checks.  

ARR-01 prints elements (1,1), (2,3) and (1,3) of a 2×3 matrix initialized with  
10×column + row. It produced `20 20 31 31 0a 20 20 33 32 0a 20 20 33 31 0a`  
with empty stderr and status 0.  

The [layout tests](../internal/syntax/storage_test.go) check addresses for the  
manual's own EQUIVALENCE example, matrices, joined groups, any statement order  
and the storage limit. They also cover each source error and changes to a DO  
index or parameter under another name.  
[Interpreter tests](../internal/interpreter/equivalence_test.go) cover shared  
numbers and labels, words read in the other mode, and array elements that share  
the cell of a DO index. [Word tests](../internal/float704/word_test.go) compare  
both number formats with octal words worked out by hand.  

## Floating-point arithmetic

[Numeric tests](../internal/float704/float_test.go) cover decimal rounding  
without an intermediate binary64 rounding, even and odd ties, the normalized  
endpoints, underflow, overflow on rounding carry, zero, and division by zero.  
A separate exact rational calculation of 1.1⁴ gave 49127043/33554432 for a  
literal exponent and 98254087/67108864 for a variable exponent after rounding  
each multiply. The floating-exponent test compares against √2 within one 704  
unit in the last place.  

[Syntax tests](../internal/syntax/floating_test.go) cover numeric spelling,  
mode errors, powers, and fixed-only DO parameters and I-format items.  
[Interpreter tests](../internal/interpreter/floating_test.go) cover both  
assignment conversions, floating arrays and IF, exponent classes, truncation  
near the fixed endpoints, and runtime failure positions.  

FLOAT-01 exercises the three IF branches and printed  
`20 20 20 20 36 0a 20 20 20 2d 33 0a 20 20 20 20 37 0a`. The comparison uses  
the documented host model.  

## Formatted input and output

[Syntax checks](../internal/syntax/io_test.go) cover counted Hollerith,  
precision, group limits, format references, and writes to active DO controls.  
[Interpreter checks](../internal/interpreter/io_test.go) cover signed/modulo  
integer input, decimal placement, exponent spelling, scale and rounding, data  
EOF and reader failures. They also check 72 data columns, 120 printer columns,  
preservation of a carriage-control character, formatted record write failures,  
and output emitted before an error. Reversion resumes at the last group, stops  
if that section cannot consume a remaining list item, and handles slash and  
list exhaustion. READ and PRINT share Hollerith replacements within a run.  
Whole-array order and explicit nested implied DO order are checked against the  
manual and Addendum IX.  

[Tape tests](../internal/interpreter/tape_test.go) cover writes after REWIND,  
BACKSPACE at the start and over a file mark, units from a variable, records of  
several lines and of 120 columns, loaded and saved tapes, and each runtime  
failure. They also check a 72-column punched card and punch failures.  
[Syntax tests](../internal/syntax/tape_test.go) cover the statement forms and  
units outside 1 through 10. TAPE-01 runs in the CLI tests, and a second deck  
reads its punched card and its saved tape. The CLI tests also check that a  
rejected deck keeps an existing punch file and a failed run an existing tape  
file.  

[Word tests](../internal/interpreter/words_test.go) cover records of mixed  
modes, short and long lists, skipped records and marks, both array orders,  
drum locations modulo 2048, words read in the other mode, and each runtime  
failure. They also check that drums start empty on every run. The syntax tests  
cover the four statement forms and the restricted drum list.  

IO-01 reads two cards and writes three printer records. The  
[CLI deck test](../cmd/fortran1/deck_test.go) verifies exact bytes, empty  
stderr and status 0.  

## Functions

The  
[IBM built-in table scan](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=15)  
confirms the extrema variants ending in 0F and 1F and the minimum of two  
arguments. Addendum III supplies the four additional names. The  
[April shipment letter](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Backus_to_Greenstadt-1957_04_24.pdf#page=2)  
identifies SQRTF as CL SQR3. D-FUNC and D-LIB document the host choices where  
executable 704 behavior is unverified.  

[Binding tests](../internal/syntax/function_test.go) cover arity, modes,  
seven-character names, variable conflicts, unavailable routines, definition  
order, and non-executable labels.  
[Runtime tests](../internal/interpreter/function_test.go) cover all 18  
built-ins, SQRTF, signed remainders, out-of-range conversions, dummy and  
free-variable scope, and subscripted actual arguments.  

The [CLI deck test](../cmd/fortran1/deck_test.go) compares FUNC-01A against an  
independent decimal substitution result. The width-twelve record contains four  
spaces, `108.2714`, and LF. The CLI exits 0 with empty stderr.  

## Historical and original decks

The [deck inventory](deck-inventory.md) records the source listing, input  
cards, changes, and independent derivation for each adaptation. MAX-01A  
matches the October 1956 manual’s carriage-control and print-wheel layout.  
SYM-01A and SYM-01B produce the ordered triples described by the original tape  
algorithm, on the printer and through a binary tape.  
FUNC-01A retains the two April 1957 primer formulas and matches their  
numerical result after substitution. The available IBM sources describe the  
listings and output layout. The expected records in this repository are  
derived from those sources and the supplied test inputs.  

[CLI deck tests](../cmd/fortran1/deck_test.go) cover all seventeen original and  
adapted fixtures with exact stdout, exact stderr and exit 0. IBM’s unchanged  
MAX-01 also runs, with `STOP 77777` on stderr. The suite checks positioned  
diagnostics from the unadapted symmetry fragment and the two  
[negative decks](../testdata/negative). A missing branch label prevents an  
earlier PRINT from running. A bad subscript during execution preserves the  
record already printed. Additional tests cover failed data and printer  
streams, invalid numeric input, and EOF partway through MAX-01A. The same CLI  
process reruns MAX-01A after those data errors, including a different input  
that gives 12.50, then reproduces the original output. The built executable  
also returned status 1 for data EOF, an output redirected to `/dev/full`, and  
a closed stdout pipe.  

The ZetCode comparison used the article’s FORTRAN 66 and Fortran 2018 sources  
with GNU Fortran 13.2.0. Their stdout and the visible 704 columns matched byte  
for byte. The modern compiler is needed only for repeating that comparison.  
[ZetCode source and published output](https://zetcode.com/fortran/standards/)  

## Example transcripts

The [README summation example](../README.md#build-and-run) shows the first  
printer record. These examples show formatted I/O and the ZetCode standards  
companion. Run them from the repository root with a built executable.  

Run formatted READ and PRINT with the supplied data cards on stdin.  

```sh
./fortran1 run testdata/original/formatted.deck < testdata/original/formatted.data
```

```text
  22 12 21 11
  11 21 12 22
 X=  1.75 Y=-0.250E 01 END
```

Run the FORTRAN I companion to ZetCode’s standards comparison.  

```sh
./fortran1 run testdata/original/standards.deck
```

```text
     1       1       1
     2       4       8
     3       9      27
     4      16      64
     5      25     125
 SUM    55
```

## Coverage summary

| Release claim | Evidence or decision | Representative checks |
| --- | --- | --- |
| Source card fields, continuation limit, lexical blanks, positions, pre-execution label resolution | M PDF 9–12 and 51, D-CARD | T-CARD `TestCardAssembly`, `TestContinuationLimit`, `TestHollerith` and `TestBadCards`. T-PARSE `TestLabelAndRangeFailures`. T-DECK `TestRejectedDecks` |
| Arithmetic, powers, and both assignment conversions | M PDF 11–12 and 16–18, A IV and XII, H PDF 8, D-FIX and D-FLOAT | T-FIX `TestFixedArithmetic`. T-FLOAT `TestPowerClassesInSource`, `TestDecimalRoundsDirectly`, `TestRangeAndPrimitiveRounding`, and `TestFloatingAssignmentLimits` |
| Arithmetic IF, all forms of GO TO, ASSIGN, FREQUENCY, CONTINUE, STOP, and DO with variable parameters and shared terminals | M PDF 19–25, A V and VII–VIII, VI and XI, D-DO, D-HALT, D-TRANSFER, D-SWITCH and D-FREQ | T-CTRL `TestArithmeticIfAndDirectGoTo`, `TestSwitches`, `TestSwitchSourceFailures`, `TestFrequency`, `TestNumberedStop`, `TestDOParametersAndTerminals`, and `TestControlRuntimeFailures`. T-FIX `TestLoopBoundariesAndStop` |
| PAUSE, SENSE LIGHT, IF (SENSE LIGHT) and IF (SENSE SWITCH) | M PDF 20–21, A VIII, D-PAUSE and D-SENSE | T-CTRL `TestSenseLights`, `TestSenseSwitches`, `TestPause`, and `TestConsoleSourceFailures`. T-DECK `TestConsoleDeck` |
| IF ACCUMULATOR OVERFLOW, IF QUOTIENT OVERFLOW and IF DIVIDE CHECK | M PDF 21, H PDF 11 and 23, D-TRIGGER | T-CTRL `TestTriggerStatements` and `TestTriggerTestIsSelective`. T-FLOAT `TestTriggers` and `TestTriggerRuntimeFailures`. T-DECK `TestDivisionDeck` |
| DIMENSION, indexed storage, both numeric modes, and bounds | M PDF 12–13 and 37, D-ARRAY | T-ARRAY `TestDimensionLayout`, `TestDimensionAndSubscriptFailures`, `TestArrayStorageOrder`, and `TestArrayRuntimeFailures`. T-FLOAT `TestFloatingDeck` |
| EQUIVALENCE and cells shared between modes | M PDF 38–39 and 42, H PDF 8, D-EQUIV | T-ARRAY `TestEquivalenceLayout`, `TestEquivalenceFailures`, `TestEquivalence`, `TestEquivalenceRuntimeFailures` and `TestWordsInTheOtherMode`. T-DECK `TestDeckAcceptance` |
| READ and PRINT lists, FORMAT fields and groups, scaling, reversion, and carriage control | M PDF 26–31, A IX and corrected X, D-PRINT, D-FORMAT, D-DATA and D-DECIMAL | T-IO `TestFormatFields`, `TestIOBindingFailures`, `TestFormattedTransfers`, `TestFormattedTransferFailures`, and `TestFormattedRecordBoundaries` |
| PUNCH, READ INPUT TAPE, WRITE OUTPUT TAPE, END FILE, REWIND and BACKSPACE | M PDF 28 and 31–36, D-PUNCH and D-TAPE | T-IO `TestTapeStatements`, `TestTapeSourceFailures`, `TestTapes`, `TestPunch`, `TestTapeRuntimeFailures` and `TestPunchFailures`. T-DECK `TestTapeDeck` and `TestDeviceFileFailures` |
| READ TAPE, WRITE TAPE, READ DRUM and WRITE DRUM | M PDF 34–35 and 44–45, H PDF 37, D-WORD and D-DRUM | T-IO `TestWordStatements`, `TestWordSourceFailures`, `TestWordTransfers`, `TestWordRuntimeFailures` and `TestDrumsStartEmpty`. T-DECK `TestDeckAcceptance` and `TestDeviceFileFailures` |
| Eighteen built-ins, statement functions, and SQRTF | M PDF 14–15, A II–III, P2 PDF 14–15, L PDF 2, D-FUNC and D-LIB | T-FUNC `TestFunctionBindingFailures`, `TestInstalledFunctionResults`, `TestStatementFunctionScope`, and `TestFunctionRuntimeFailures` |
| CLI exit status and streams, record preservation on failure, and fresh state per run | D-CLI, D-PRINT and D-HALT | T-DECK `TestDeckAcceptance`, `TestRejectedDecks`, `TestDeckRepeatedRuns`, and `TestDeckStreamFailures`. `TestCLIErrors` in [CLI error tests](../cmd/fortran1/main_test.go) |

See the [statement inventory](conformance.md#statement-inventory) for the  
statements and missing library functions, [evidence limits](conformance.md#evidence-limits) for remaining  
historical uncertainties, and  
[excluded historical material](deck-inventory.md#excluded-historical-material)  
for the decks and records outside the successful comparisons.  
