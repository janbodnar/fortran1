# FORTRAN I (1957) interpreter specification

Batch 1 baseline. The target is the IBM 704 FORTRAN source language
released in April 1957. Build a Linux command-line interpreter in Go for
ZetCode’s historical examples. Credit transcripts as “FORTRAN I (1957)
reimplementation.” The first deliverable is a working subset. Compiler
optimization, machine instruction simulation, and physical devices are out
of scope.

[Original brief](preliminary.md) · [Work batches](batches.md) ·
[Evidence](CONFORMANCE.md) · [Decisions](COMPATIBILITY.md) ·
[Acceptance matrix](docs/requirements.md) · [Deck inventory](testdata/examples.md)

## 1. Evidence and release scope

Use the source register in CONFORMANCE.md. Check amendments and corrections
against dated release evidence before marking a rule confirmed for April.
Record the applicable edition, page, conflicting evidence and disposition.
Keep the historical evidence, implementation status and host choices in
separate fields. Later compilers may corroborate a shared example when the
version is known. They cannot establish April availability on their own.

The first four batches use the grammar below. Section 5 extends the control
grammar from Batch 5. The historical evidence register
records which remaining statements are planned, deferred or unresolved. Extend the grammar alongside each
later feature. Resolve conflicts before implementing the affected behavior.
Preserve the original text of any corrected deck alongside the adaptation.

## 2. Host interface and execution model

Use the proposed Linux conventions in COMPATIBILITY.md. The first command is
`fortran1 run <deck>`. A line of source represents a physical card.
Keep source input, data input, printer output and diagnostics independent.
The CLI opens the source file and supplies streams to the Go core. Each run
starts with fresh variables, control state and I/O cursors.

Process the whole source before execution. Retain the card and column of
each contributing character. Build positioned statements, collect labels,
check references and modes, then translate to a linear instruction sequence.
Resolve executable destinations and format references separately. Keep the
original location on each instruction and operand. Non-executable statements
supply metadata and never become execution steps.

Reject duplicate, missing and inappropriate targets before any output.
Distinguish malformed source, unsupported features, runtime failures and
host I/O errors. Include the source location where applicable and preserve
already emitted records on runtime failure. A failed write must reach the CLI.
Keep optional execution limits in the host layer and identify their effects
as host policy.

## 3. Cards and first grammar

Extract columns 1–5 for the label, 6 for continuation, 7–72 for statement
text and 73–80 for identification. Ignore identification in parsing and
recognize a comment by C in column 1. Accept one initial card with a blank or zero in column 6 and up to nine
continuations with nonblank, nonzero marks. Ignore blanks in statement
syntax outside counted text. Use Appendix A and D-CARD for character mapping. Preserve counted Hollerith characters through normalization.
Classify a statement from its complete form, allowing names that begin with
statement keywords. [Manual, source cards](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=9)

The initial grammar below describes the minimum runnable subset after card
assembly. Quoted tokens are literal. A label comes from the card field.
The general expression grammar and full DO syntax are later extensions.

```text
statement  = [label] (assignment | loop | "CONTINUE" | print | "STOP")
           | label "FORMAT" "(" "I" width ")"
assignment = fixedName "=" sum
sum        = ["+" | "-"] term { ("+" | "-") term }
term       = factor { ("*" | "/") factor }
factor     = unsigned | fixedName | "(" sum ")"
loop       = "DO" label fixedName "=" unsigned "," unsigned
print      = "PRINT" label "," fixedName
fixedName  = initial { letter | digit }
initial    = "I" | "J" | "K" | "L" | "M" | "N"
unsigned   = digit { digit }
label      = unsigned
width      = unsigned
```

Use uppercase letters and decimal digits. Enforce the variable name limit
of six characters. Labels and unsigned literals contain one to five digits
and have values from 0 through 32767. Widths are 1 through 120 under D-FORMAT.
Only the initial or parenthesized expression may start with a sign. Apply
multiplication and division before addition and subtraction. Within each
level evaluate left to right.

The initial DO requires positive ascending bounds, an executable first
statement and a following labeled CONTINUE. Apply D-DO for index and range
validation. PRINT takes a single fixed-point variable and refers to a labeled
FORMAT. Require bare STOP as the last executable statement in the initial
subset, including when a FORMAT follows it. A numbered STOP and terminal
transfers are later forms. Report them as unsupported in the initial subset. [Manual, variables](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=12)
· [Addenda VII–VIII](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Addenda_to_FORTRAN_Prog_Ref_Manual.pdf#page=4)

## 4. First acceptance deck

Use SUM-01 from the inventory. The five index values produce successive
sums 1, 3, 6, 10 and 15. Resolve the forward reference to format 20 before
execution. STOP ends execution. The expectations below follow the manual’s right alignment and printer
control rules plus D-PRINT. Use hex to make blanks visible.

| Observation | Expected value |
| --- | --- |
| ISUM | 15 |
| Five-character field and logical record | `20 20 20 31 35` |
| Printer action | Single space before printing |
| Visible characters | `20 20 31 35` |
| Linux stdout | `20 20 20 31 35 0a` |
| Linux stderr and exit status | Empty, 0 |

Only the Linux serialization adds LF. The first record character already
occupies a position in the field. Test an explicit control character once
Hollerith is available. [Manual, field widths](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=29)
· [Manual, printer control](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=31)

## 5. Arithmetic and control

Use D-FIX for the signed magnitude range, intermediate reduction,
truncation, canonical zero and invalid operations. For floating point use
D-FLOAT and resolve rounding, underflow and overflow in Batch 7. Specify exponentiation by operand mode and exponent
class. Record any approximation and its error criterion per operation.
Test exact record bytes independently of numerical tolerances.

Infer variable mode from the initial letter. Check expression modes before
assignment conversion. Cover functions, subscripts and exponents where the
manual permits a different mode. Test the amended fixed-to-floating assignment
with a quotient whose fractional part distinguishes conversion orders.
[Manual, expressions](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=16)
· [Addenda IV and XII](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Addenda_to_FORTRAN_Prog_Ref_Manual.pdf#page=3)

Batch 5 adds these fixed-point control forms to §3.

```text
arithmeticIf = "IF" "(" sum ")" label "," label "," label
directGoTo   = "GOTO" label
loop         = "DO" label fixedName "=" parameter "," parameter ["," parameter]
parameter    = unsigned | fixedName
```

Arithmetic IF evaluates once and chooses the negative, zero or positive
label. Resolve all three labels and GO TO labels as executable targets.
The last executable statement may be bare STOP, arithmetic IF, or a direct
GO TO. Computed GO TO, ASSIGN, assigned GO TO, and numbered STOP are deferred
until an acceptance deck needs them. [Manual, control statements](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=19)
· [Addendum VIII](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Addenda_to_FORTRAN_Prog_Ref_Manual.pdf#page=4)

A DO range starts immediately after its header and ends at its labeled
terminal, inclusive. The first statement must be executable, and the
terminal cannot be another DO or a non-executable statement. Ranges may
nest and share a terminal. Crossing ranges and redefinitions of an active
index or parameter are errors. An inner DO can read an outer index as a
parameter. After a non-transfer terminal executes, advance the innermost
unsatisfied DO. Clear normally completed indexes from the innermost out
before advancing an enclosing DO with the same terminal. An IF or GO TO
terminal follows its branch with no DO advancement. STOP halts immediately.
[Manual, DO and sequencing](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=22)
· [Addendum VII](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Addenda_to_FORTRAN_Prog_Ref_Manual.pdf#page=4)

Transfers may leave a range and retain the current index. Branching to a
DO header starts that DO normally. Entry into a range by transfer requires
a prior transfer completely outside its nest and a return to the same part
of it, without redefining any index or parameter in that nest while outside.
No intervening DO header or terminal may lie strictly between the exit and
return points. A return may target the terminal itself. Apply D-DO and
D-TRANSFER for checks and post-loop state. A subscript reference
after normal exit diagnoses an undefined index until reassignment. After a
transfer exit the same reference uses the preserved current value.
[Manual, transfer rules and index storage](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=23)
· [Manual, exit and return example](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=50)
· [Addendum V](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Addenda_to_FORTRAN_Prog_Ref_Manual.pdf#page=3)
· [Addendum XIII](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Addenda_to_FORTRAN_Prog_Ref_Manual.pdf#page=6)

## 6. Arrays and formatted I/O

Batch 6 extends the fixed-point grammar in §3 with declarations and element
references.

```text
dimension   = "DIMENSION" declaration { "," declaration }
declaration = fixedName "(" unsigned [ "," unsigned [ "," unsigned ] ] ")"
reference   = fixedName [ "(" subscript [ "," subscript [ "," subscript ] ] ")" ]
subscript   = unsigned | [ unsigned "*" ] fixedName [ ("+" | "-") unsigned ]
```

DIMENSION is non-executable and must precede the first use of every array
it declares. An array name of four or more characters cannot end in F.
Each reference supplies one subscript per declared axis. A variable in a
subscript must be a fixed-point scalar. A reference can appear as an
assignment target, expression factor or the single PRINT item.
[Manual, variables and subscripts](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=12)
· [Manual, DIMENSION](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=37)

Apply D-ARRAY to extents, size products, subscript calculations and
undefined elements. The first index varies fastest. For extents D1 and D2
the zero-based offset of (I,J,K) is (I−1) + D1×(J−1) + D1×D2×(K−1).
Batch 8 will traverse contiguous cells from the last to the first for a
whole-array formatted transfer, as amended by Addendum IX. Explicit lists
follow their written order.
[Manual, storage order](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=13)
· [Addendum IX](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Addenda_to_FORTRAN_Prog_Ref_Manual.pdf#page=4)

Keep format parsing separate from expression parsing. Expand integer PRINT
to formatted READ and the selected list forms, I, F, E, Hollerith, repetition,
record breaks and reversion. Specify sign, blanks, field overflow, rounding,
and input exhaustion for each supported form. Exercise the final correction
to addendum X with trailing Hollerith after the last numeric item, another
numeric field after list exhaustion, and a format that ends with the list
empty. Guard against a format repeatedly consuming no items.
[Addenda, final correction](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Addenda_to_FORTRAN_Prog_Ref_Manual.pdf#page=7)

## 7. Functions and small runtime

Resolve names using declaration context and IBM’s naming restrictions,
including collisions with variables. Check argument count, each argument
mode and result mode before evaluation. Keep mode conversion explicit.
The table is the working transcription for Batch 1. Check digit zero and
one against the scan. Each extrema argument has the same mode.

| Name | Arguments | Result | Operation |
| --- | --- | --- | --- |
| ABSF | 1 floating | floating | Absolute value |
| XABSF | 1 fixed | fixed | Absolute value |
| INTF | 1 floating | floating | Truncate toward zero |
| XINTF | 1 floating | fixed | Truncate toward zero |
| MODF | 2 floating | floating | Remainder |
| XMODF | 2 fixed | fixed | Remainder |
| MAX0F | 2+ fixed | floating | Maximum |
| MAX1F | 2+ floating | floating | Maximum |
| XMAX0F | 2+ fixed | fixed | Maximum |
| XMAX1F | 2+ floating | fixed | Maximum |
| MIN0F | 2+ fixed | floating | Minimum |
| MIN1F | 2+ floating | floating | Minimum |
| XMIN0F | 2+ fixed | fixed | Minimum |
| XMIN1F | 2+ floating | fixed | Minimum |

Implement these 14. Check remainder using a quotient truncated toward zero,
including negative operands. Test extrema with two and several arguments,
and verify conversion to the result mode. [Manual, built-ins](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=15)

| Additional name | Arguments | Result | Operation |
| --- | --- | --- | --- |
| FLOATF | 1 fixed | floating | Convert |
| XFIXF | 1 floating | fixed | As XINTF |
| SIGNF | 2 floating | floating | Magnitude of first with sign of second |
| XSIGNF | 2 fixed | fixed | Magnitude of first with sign of second |

Include the four addenda entries and statement functions in Batch 9 on
the release-document evidence recorded in CONFORMANCE.md. Check individual
semantics against surviving executable evidence where available. For statement functions, check placement before executable code,
distinct scalar dummy arguments, current values of free variables, restrictions
on subscripts in the body and references to earlier definitions. Test a
subscripted actual argument separately. [Addenda II–III](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Addenda_to_FORTRAN_Prog_Ref_Manual.pdf)

Provide Go implementations of individual master-tape routines only when a
selected example requires them. Record the routine’s dated provenance,
spelling, modes, domain, expected precision and failure behavior. A name in
a hypothetical manual example alone cannot establish library availability.

## 8. Release criteria

Follow the acceptance matrix through the normal CLI. Include negative decks,
stream failures and repeated runs. Compare expected values with independent
derivations or recorded historical output. Publish reproducible build and run
commands, limits, numerical departures, deferred features and example status.
Report the tested subset and evidence gaps for each release.
