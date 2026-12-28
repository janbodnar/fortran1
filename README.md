# FORTRAN I (1957) reimplementation

A Go interpreter for a tested subset of IBM 704 FORTRAN 4-1-4-1, the
April 1957 release. It runs historical examples for ZetCode’s Fortran series.
[IBM’s programmer’s reference manual](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf)
· [April 1957 operator’s manual](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Prelim_Oper_Man-1957_04_07.pdf#page=1)

## Build and run

From the repository root on Linux with Go 1.22 or later, build the executable
and run the summation deck.

```sh
go build -o ./fortran1 ./cmd/fortran1
./fortran1 run testdata/original/sum.deck
```

```text
   15
```

The first space is the printer carriage-control character. Stdout preserves
it and the two spaces of visible field padding, then adds a newline.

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

Use the [release checks](docs/requirements.md#batch-11-checks) to test and
compare all ten runnable decks, including three [IBM example adaptations](testdata/examples.md).
Credit tutorial transcripts as “FORTRAN I (1957) reimplementation.”

## Supported subset

| Area | Support | Verification |
| --- | --- | --- |
| Source cards | Fixed columns, numeric labels, column-1 C comments, and up to nine continuation cards per statement. Labels occupy columns 1–5, continuation column 6, and the statement columns 7–72. Columns 73–80 are ignored when interpreting a card. | [T-CARD and T-PARSE](docs/requirements.md#batch-2-checks) |
| Arithmetic | Fixed- and floating-point expressions, powers, and assignments with mode conversion. Names beginning with I through N are fixed point. | [T-FIX](docs/requirements.md#batch-4-checks), [T-FLOAT](docs/requirements.md#batch-7-checks) |
| Control | Arithmetic IF, direct GO TO, CONTINUE, bare STOP, and labeled DO with nesting, shared terminals, and variable parameters. | [T-CTRL](docs/requirements.md#batch-5-checks) |
| Arrays | DIMENSION with one to three axes, restricted subscripts, and both numeric modes. The first index varies fastest in storage. Whole-array formatted transfers traverse that order in reverse. | [T-ARRAY](docs/requirements.md#batch-6-checks), [T-IO](docs/requirements.md#batch-8-checks) |
| Formatted I/O | READ and PRINT with scalars, array elements, whole arrays, or nested implied DO lists. FORMAT handles I, F, E, Hollerith text, numeric repetition, one level of repeated groups, scale factors, slash, and reversion. | [T-IO](docs/requirements.md#batch-8-checks) |
| Functions | IBM’s 14 baseline built-ins, four Addendum III built-ins, statement functions defined before the first executable statement, and the tape-library function SQRTF. | [T-FUNC](docs/requirements.md#batch-9-checks) |

## Linux conventions and limits

- The CLI reads one physical card per line. Source comes from the named file
  and READ data comes from stdin. Both streams accept LF, CRLF, and a final
  unterminated line. Cards have up to 80 printable ASCII columns. READ fields
  use columns 1–72.
- Stdout contains logical printer records up to 120 columns, with their
  original carriage-control byte, field padding, and a terminating LF.
  IBM FORTRAN I sent PRINT to a line printer. Physical paper motion is deferred.
  The project keeps expected printer records in the Go tests. Stderr carries diagnostics. Exit status
  is 0 for normal STOP, 1 for source, execution or I/O errors, and 2 for usage
  errors. A runtime error preserves records already emitted. [IBM’s description of PRINT](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=33)
- Fixed-point arithmetic uses a signed magnitude of up to 32767 and reduces
  intermediate magnitudes modulo 32768. Floating-point arithmetic uses
  normalized 27-bit fractions with exponents −128 through +127 and nearest-even
  rounding. Floating exponents use Go’s binary64 power before rounding to the
  27-bit model. SQRTF uses the model precision and diagnoses negative input.
  These source-level arithmetic rules and decimal I/O rounding are documented
  in the [compatibility decisions](COMPATIBILITY.md).
- Undefined reads, out-of-bounds subscripts, division by zero, and record or
  field overflow are errors. The host allows at most 32,768 array cells per
  deck.

Computed or assigned GO TO, ASSIGN, numbered STOP, EQUIVALENCE, FREQUENCY,
and console and peripheral operations are deferred. The conformance register
lists the full statement inventory, unavailable tape routines, and open
questions about the surviving addenda and original 704 behavior.
[Conformance register](CONFORMANCE.md#statement-inventory)

- [Implementation specification](fortran1-spec.md)
- [20 runnable FORTRAN I examples](docs/examples.md)
- [Work batches](batches.md)
- [Acceptance checks](docs/requirements.md)
- [Deck inventory and historical provenance](testdata/examples.md)
