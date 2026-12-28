# FORTRAN I (1957) interpreter specification

The interpreter runs the IBM 704 FORTRAN source language released in April  
1957, with all 32 statement types of the manual’s Appendix B. Six functions of  
the tape library are missing. It runs on Linux and supports ZetCode’s FORTRAN I  
series. Credit transcripts as “FORTRAN I (1957) reimplementation.”  
Compiler optimization, machine instruction simulation, and device timing are  
out of scope. Console, punch, tapes and drums are modeled at source level.  

[Historical evidence](conformance.md) ·  
[Compatibility decisions](compatibility.md) · [Verification](verification.md)  
· [Deck inventory](deck-inventory.md)  

## 1. Evidence and release scope

The target is IBM’s April 1957 release, FORTRAN 4-1-4-1. The 1954 proposal,  
FORTRAN II, and modern Fortran provide comparison material. A later compiler  
run can corroborate an example or behavior shared across releases when the  
compiler version is known. Evidence of April availability comes from dated  
sources around the original release.  

The [conformance register](conformance.md) records the historical sources,  
implemented statements, missing library functions, and open questions about revisions and  
behavior. The [deck inventory](deck-inventory.md) records original  
transcriptions, their adaptations, and the basis for expected results.  

## 2. Host interface and execution model

The CLI command is `fortran1 run [options] <deck>`. The options are  
`--switch 1,3`, `--punch FILE`, `--load-tape N=FILE` and `--save-tape N=FILE`,  
described under D-SENSE, D-PUNCH and D-TAPE. Each line in the source file  
represents a physical card. The CLI opens the source file and supplies  
separate streams for data input, printer output and diagnostics. Each run  
starts with fresh variables, control state and I/O cursors.  
[Linux compatibility conventions](compatibility.md)  

Process the whole source before execution. Retain the card and column of each  
contributing character. Build positioned statements, collect labels, check  
references and modes, then translate to a linear instruction sequence. Resolve  
executable destinations and format references separately. Keep the original  
location on each instruction and operand. Non-executable statements supply  
metadata and never become execution steps.  

Reject duplicate, missing and inappropriate targets before any output.  
Distinguish malformed source, unsupported features, runtime failures and host  
I/O errors. Include the source location where applicable and preserve already  
emitted records on runtime failure. A failed write must reach the CLI. Keep  
optional execution limits in the host layer and identify their effects as host  
policy.  

## 3. Source cards and summation grammar

Extract columns 1–5 for the label, 6 for continuation, 7–72 for statement text  
and 73–80 for identification. Ignore identification in parsing and recognize a  
comment by C in column 1. Accept one initial card with a blank or zero in  
column 6 and up to nine continuations with nonblank, nonzero marks. Ignore  
blanks in statement syntax outside counted text. Use Appendix A and D-CARD for  
character mapping. Preserve counted Hollerith characters through  
normalization. Classify a statement from its complete form, allowing names  
that begin with statement keywords.  
[Manual, source cards](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=9)  

This grammar covers the integer summation example after card assembly. Quoted  
tokens are literal. A label comes from the card field. Sections 5–7 cover the  
broader expression, control, I/O and function forms.  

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

Use uppercase letters and decimal digits. Enforce the variable name limit of  
six characters. Labels and unsigned literals contain one to five digits and  
have values from 0 through 32767. Widths are 1 through 120 under D-FORMAT.  
Only the initial or parenthesized expression may start with a sign. Apply  
multiplication and division before addition and subtraction. Within each level  
evaluate left to right.  

The summation DO has positive bounds, an executable first statement and a  
labeled CONTINUE terminal. D-DO defines index and range validation. Its PRINT  
takes one fixed-point variable and refers to a labeled FORMAT. A bare STOP  
ends the program.  
[Manual, variables](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=12)  
·  
[Addenda VII–VIII](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Addenda_to_FORTRAN_Prog_Ref_Manual.pdf#page=4)  

## 4. First acceptance deck

Use SUM-01 from the inventory. The five index values produce successive sums  
1, 3, 6, 10 and 15. Resolve the forward reference to format 20 before  
execution. STOP ends execution. The expectations below follow the manual’s  
right alignment and printer control rules plus D-PRINT. Use hex to make blanks  
visible.  

| Observation | Expected value |
| --- | --- |
| ISUM | 15 |
| Five-character field and logical record | `20 20 20 31 35` |
| Printer action | Single space before printing |
| Visible characters | `20 20 31 35` |
| Linux stdout | `20 20 20 31 35 0a` |
| Linux stderr and exit status | Empty, 0 |

Only the Linux serialization adds LF. The first record character already  
occupies a position in the field. IO-01 exercises a Hollerith carriage-control  
column.  
[Manual, field widths](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=29)  
·  
[Manual, printer control](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=31)  

## 5. Arithmetic and control

Variable names beginning I through N are fixed point. The remaining initial  
letters denote floating point, including for array elements. A floating  
constant requires a decimal point and at least one decimal digit. It may have  
an E exponent with an optional sign. A leading sign uses the ordinary  
expression rules. Addition, subtraction, multiplication and division each  
require operands of the same mode. A fixed scalar in a subscript and a fixed  
exponent on a floating base are valid. Arithmetic IF branches on the result in  
its original mode.  
[Manual, constants and variables](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=11)  
·  
[Manual, expressions](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=16)  

Evaluate the right-hand side in its own mode before assignment conversion. A  
fixed result converts exactly to floating, so `A=7/2` assigns 3 and `A=7./2.`  
assigns 3.5. A floating result assigned to a fixed destination truncates  
toward zero after the floating calculation, so `I=-3.569` assigns −3. The host  
checks the range of the resulting integer.  
[Manual, arithmetic formulas](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=18)  
·  
[Addendum IV](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Addenda_to_FORTRAN_Prog_Ref_Manual.pdf#page=3)  

Use D-FIX for signed magnitude and modulo 32768. Under D-FLOAT a nonzero value  
has magnitude `f × 2^e`, where `1/2 ≤ f < 1`, the fraction has 27 bits and  
`−128 ≤ e ≤ 127`. The smallest magnitude is `2^-129` and the largest is  
`(1 − 2^-27) × 2^127`. Decimal parsing and basic operations round directly to  
those 27 bits before the exponent check. Underflow of a nonzero rounded result  
and overflow are diagnosed or, under D-TRIGGER, turn on a trigger. Exact zero, including cancellation or a negative  
zero in source, becomes canonical zero. This is a source-level model. The 704  
machine instructions use register-specific alignment and discarded or retained  
low bits and set machine flags on exceptions. The Linux interpreter uses  
nearest-even rounding and reports those exceptions directly unless the deck  
tests for them.  
[IBM 704 floating-word format](https://www.ibiblio.org/apollo/Documents/IBM704ElectronicDataProcessingMachineManualOfOperation.pdf#page=8)  
·  
[IBM 704 machine arithmetic](https://www.ibiblio.org/apollo/Documents/IBM704ElectronicDataProcessingMachineManualOfOperation.pdf#page=22)  

Exponentiation binds more tightly than multiplication and division.  
Parentheses are required to nest powers or put a signed expression on the  
right of `**`. The result has the mode of the base. A fixed base requires a  
fixed exponent.  

| Exponent | Rule |
| --- | --- |
| Fixed literal 1 through 7 | Repeated multiplication. For a fixed base the equivalent modular result is exact under D-FIX |
| Other fixed exponent | Multiply the applicable successive squares and take a reciprocal for negative exponents. A fixed base of magnitude greater than one returns zero for a negative exponent. Floating intermediates are rounded at each step with an extended exponent range until the result is checked |
| Floating exponent | Compute the power of the base's magnitude using Go's binary64 power, then round and check the result as a 704 value |

A zero base returns zero, including with a zero or negative exponent. The  
fixed and floating arithmetic tests compare exact results under the  
interpreter model for basic operations and powers with fixed exponents. For  
powers with floating exponents, the numeric check against √2 allows one 704  
unit in the last place. This tolerance applies to the tested case and does not  
establish a bound against IBM's original power routine.  
[Manual, power grammar](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=17)  
·  
[Addendum XII](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Addenda_to_FORTRAN_Prog_Ref_Manual.pdf#page=5)  

The interpreter supports arithmetic IF, direct GO TO, and labeled DO with  
constant or variable bounds and an optional increment.  

```text
arithmeticIf = "IF" "(" sum ")" label "," label "," label
directGoTo   = "GOTO" label
computedGoTo = "GOTO" "(" labels ")" "," fixedName
assignedGoTo = "GOTO" fixedName "," "(" labels ")"
assign       = "ASSIGN" label "TO" fixedName
labels       = label { "," label }
frequency    = "FREQUENCY" estimate { "," estimate }
estimate     = label "(" unsigned { "," unsigned } ")"
stop         = "STOP" [ octal ]
pause        = "PAUSE" [ octal ]
senseLight   = "SENSELIGHT" unsigned
lightIf      = "IF" "(" "SENSELIGHT" unsigned ")" label "," label
switchIf     = "IF" "(" "SENSESWITCH" unsigned ")" label "," label
triggerIf    = "IF" trigger label "," label
trigger      = "ACCUMULATOROVERFLOW" | "QUOTIENTOVERFLOW" | "DIVIDECHECK"
loop         = "DO" label fixedName "=" parameter "," parameter ["," parameter]
parameter    = unsigned | fixedName
```

Arithmetic IF evaluates once and chooses the negative, zero or positive label.  
Resolve all three labels and GO TO labels as executable targets. The last  
executable statement may be STOP, any IF, or any GO TO.  

Computed GO TO selects a label by the value of an unsubscripted fixed-point  
variable, counting from 1. ASSIGN stores a statement label in such a variable,  
and assigned GO TO transfers to the label stored last, which must appear in  
its list. An assigned variable is not a number until another statement stores  
one. ASSIGN counts as a write to a DO index or parameter. When an assigned  
GO TO lies in a DO nest, its targets inside that nest must share the exclusive  
range of a single DO. Apply D-SWITCH to values and labels outside the lists.  
[Addendum VI](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Addenda_to_FORTRAN_Prog_Ref_Manual.pdf#page=3)  

FREQUENCY is non-executable. Check each label and the number of estimates,  
which is one per label for a computed GO TO, three for an arithmetic IF, two  
for IF (SENSE SWITCH) and the three trigger tests, and one for a DO. Then ignore the estimates. STOP n takes up to five octal digits and  
displays them under D-HALT.  
[Manual, FREQUENCY](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=39)  
·  
[Manual, control statements](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=19)  
·  
[Addendum VIII](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Addenda_to_FORTRAN_Prog_Ref_Manual.pdf#page=4)  

PAUSE n takes the same octal number as STOP n, displays it under D-PAUSE and  
continues with the next statement. It is an ordinary statement, so DO  
sequencing follows it at a terminal, and it cannot end the program. SENSE  
LIGHT 0 turns the four sense lights off, and SENSE LIGHT 1 through 4 turns one  
on. IF (SENSE LIGHT i) goes to its first label if light i is on and to its  
second label if it is off, then leaves the light off. IF (SENSE SWITCH i) goes  
to its first label if switch i, 1 through 6, is down and to its second label if  
it is up. It leaves the switch unchanged. Light and switch numbers are  
constants, and a number outside its range is a source error. Both tests are  
transfers in a DO range. Apply D-SENSE to the initial state.  
[Manual, console statements](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=20)  

IF ACCUMULATOR OVERFLOW, IF QUOTIENT OVERFLOW and IF DIVIDE CHECK take no  
parentheses. Each goes to its first label if its trigger is on and to its  
second label if it is off, then leaves the trigger off. They are transfers in a  
DO range. Collect the tested triggers before execution. An arithmetic event  
with a tested trigger turns on its triggers, and the assignment leaves its  
variable undefined. Any other event stops the run. Apply D-TRIGGER to the  
choice of trigger.  
[Manual, trigger tests](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=21)  
·  
[IBM 704 overflow tables](https://www.ibiblio.org/apollo/Documents/IBM704ElectronicDataProcessingMachineManualOfOperation.pdf#page=23)  

A DO range starts immediately after its header and ends at its labeled  
terminal, inclusive. The first statement must be executable, and the terminal  
cannot be another DO or a non-executable statement. Ranges may nest and share  
a terminal. Crossing ranges and redefinitions of an active index or parameter  
are errors. An inner DO can read an outer index as a parameter. After a  
non-transfer terminal executes, advance the innermost unsatisfied DO. Clear  
normally completed indexes from the innermost out before advancing an  
enclosing DO with the same terminal. An IF or GO TO terminal follows its  
branch with no DO advancement. STOP halts immediately.  
[Manual, DO and sequencing](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=22)  
·  
[Addendum VII](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Addenda_to_FORTRAN_Prog_Ref_Manual.pdf#page=4)  

Transfers may leave a range and retain the current index. Branching to a DO  
header starts that DO normally. Entry into a range by transfer requires a  
prior transfer completely outside its nest and a return to the same part of  
it, without redefining any index or parameter in that nest while outside. No  
intervening DO header or terminal may lie strictly between the exit and return  
points. A return may target the terminal itself. Apply D-DO and D-TRANSFER for  
checks and post-loop state. A subscript reference after normal exit diagnoses  
an undefined index until reassignment. After a transfer exit the same  
reference uses the preserved current value.  
[Manual, transfer rules and index storage](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=23)  
·  
[Manual, exit and return example](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=50)  
·  
[Addendum V](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Addenda_to_FORTRAN_Prog_Ref_Manual.pdf#page=3)  
·  
[Addendum XIII](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Addenda_to_FORTRAN_Prog_Ref_Manual.pdf#page=6)  

## 6. Arrays and formatted I/O

DIMENSION declares fixed- or floating-point arrays. Element references follow  
the same variable mode rules as scalars.  

```text
dimension   = "DIMENSION" declaration { "," declaration }
declaration = name "(" unsigned [ "," unsigned [ "," unsigned ] ] ")"
reference   = name [ "(" subscript [ "," subscript [ "," subscript ] ] ")" ]
subscript   = unsigned | [ unsigned "*" ] fixedName [ ("+" | "-") unsigned ]
name        = letter { letter | digit }
```

DIMENSION is non-executable and must precede the first use of every array it  
declares. An array name of four or more characters cannot end in F. Each  
reference supplies one subscript per declared axis. A variable in a subscript  
must be a fixed-point scalar. A reference can appear as an assignment target  
or expression factor. A fixed-point reference can also appear as the single  
I-format PRINT item.  
[Manual, variables and subscripts](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=12)  
·  
[Manual, DIMENSION](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=37)  

Apply D-ARRAY to extents, size products, subscript calculations and undefined  
elements. The first index varies fastest. For extents D1 and D2 the zero-based  
offset of (I,J,K) is (I−1) + D1×(J−1) + D1×D2×(K−1). Whole-array READ and  
PRINT traverse contiguous cells from the last to the first as amended by  
Addendum IX. Explicit lists follow their written order, including repeated  
lists with nested implied DOs. Implied DOs use the bounds and index rules in  
D-DO. READ applies each field before resolving the next list item. For  
example, `READ 30,K,A(K)` uses the newly read value of K when locating the  
element.  
[Manual, storage order and lists](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=27)  
·  
[Addendum IX](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Addenda_to_FORTRAN_Prog_Ref_Manual.pdf#page=4)  

EQUIVALENCE is non-executable and lets several names share storage.  

```text
equivalence = "EQUIVALENCE" group { "," group }
group       = "(" location "," location { "," location } ")"
location    = name [ "(" unsigned ")" ]
```

The number counts cells from 1 in storage order, also for a matrix, and  
defaults to 1. Collect the groups of the whole deck, join those that share a  
name, and reject a contradiction before execution. A store under one name  
changes the value under all names. An assignment, READ, ASSIGN or DO may not  
change the index or a parameter of an active DO under another name. Apply  
D-EQUIV to cells shared between modes.  
[Manual, EQUIVALENCE](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=38)  

A labeled FORMAT supplies fields for a READ or PRINT. I fields transfer fixed  
variables and F and E fields transfer floating variables. The digits after the  
dot specify precision modulo ten. READ treats a punched decimal point as  
authoritative and otherwise uses the descriptor's decimal places. E input  
accepts an exponent introduced by E or a sign. Apply D-DATA, D-FORMAT and  
D-DECIMAL to bounds, scaling, and diagnostics.  
[Manual, conversion and data fields](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=31)  

FORMAT accepts repeated numeric fields and one level of repeated groups. Slash  
ends a logical record. When items remain at format end, start a new record and  
resume at the last group or at the beginning if there is no group. On list  
exhaustion, process intervening Hollerith text and record breaks until the  
next numeric field or the end of the format. A list can be omitted for a  
Hollerith-only transfer. READ replaces each Hollerith field with the  
characters from that card. Later PRINT statements using the same FORMAT see  
the replacement text for the rest of that run.  
[Manual, Hollerith and reversion](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=30)  
·  
[Addenda, final correction](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Addenda_to_FORTRAN_Prog_Ref_Manual.pdf#page=7)  

Five statements share the lists and FORMAT rules above.  

```text
transfer = ("READ" | "PRINT" | "PUNCH") label [ "," list ]
         | ("READ INPUT TAPE" | "WRITE OUTPUT TAPE") unit "," label [ "," list ]
control  = ("END FILE" | "REWIND" | "BACKSPACE") unit
unit     = unsigned | fixedName
```

| Statement | Medium | Longest record |
| --- | --- | --- |
| READ | data cards on stdin | 72 columns |
| PRINT | printer on stdout | 120 columns |
| PUNCH | cards in the `--punch` file | 72 columns |
| READ INPUT TAPE | tape unit | 120 columns |
| WRITE OUTPUT TAPE | tape unit | 120 columns |

A unit is 1 through 10. Check a constant before execution and a variable when  
its statement runs. A tape is a sequence of records and end-of-file marks with  
a position between two of them. A write adds a record at the position and  
removes everything after it. END FILE does the same with a mark. REWIND goes  
to the start. BACKSPACE goes back over one record or mark and has no effect at  
the start. Reading a mark or the end of the tape is a runtime failure. Apply  
D-PUNCH and D-TAPE to the files.  
[Manual, unit records](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=28)  
·  
[Manual, PUNCH and decimal tapes](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=32)  
·  
[Manual, END FILE, REWIND and BACKSPACE](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=36)  

Four statements transfer machine words without a FORMAT.  

```text
words    = "READ TAPE" unit [ "," list ]
         | "WRITE TAPE" unit "," list
         | ("READ DRUM" | "WRITE DRUM") drum "," location "," names
drum     = unsigned | fixedName
location = unsigned | fixedName
names    = name { "," name }
```

WRITE TAPE writes one record with one word for each list item. READ TAPE reads  
one record and moves the tape behind it, even if the list is shorter. Without  
a list, it skips one record or one file mark. Decimal and binary records can  
stand on the same tape, but each kind needs its own READ statement.  

A drum is 1 through 8 and a location is taken modulo 2048. A drum list holds  
only names without subscripts. An array name transfers the whole array, first  
element first. On tape, the name of an array follows the reversed order that  
READ and PRINT use. The manual limits the complexity of tape lists for reasons  
of timing. The interpreter does not enforce these limits. Apply D-WORD and  
D-DRUM to the words.  
[Manual, READ TAPE and READ DRUM](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=34)  
·  
[Manual, WRITE TAPE and WRITE DRUM](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=35)  
·  
[Manual, lists for binary tape](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=44)  

## 7. Functions and small runtime

Function names have four to seven alphanumeric characters, begin with a letter  
and end in F. A leading X marks a fixed-point result, while other initial  
letters mark floating-point results. Subscripted variable names of four or  
more characters cannot end in F. A global scalar or array name cannot equal  
the name of a function defined or called in the program with the terminal F  
removed. Resolve and check signatures before execution. The original table  
uses digits `0` and `1` for the fixed and floating arguments of extrema,  
respectively. All extrema arguments have the same mode.  
[Manual, names and signatures](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=14)  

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

Remainder uses a quotient truncated toward zero and retains the sign of the  
dividend when nonzero. Extrema choose the input value first and then convert  
it to the result mode. Floating-to-fixed results truncate toward zero and are  
checked against the signed 15-bit magnitude range.  
[Manual, built-ins and remainder](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=15)  

| Additional name | Arguments | Result | Operation |
| --- | --- | --- | --- |
| FLOATF | 1 fixed | floating | Convert |
| XFIXF | 1 floating | fixed | As XINTF |
| SIGNF | 2 floating | floating | Magnitude of first with sign of second |
| XSIGNF | 2 fixed | fixed | Magnitude of first with sign of second |

Define statement functions before the first executable statement. DIMENSION  
and FORMAT may precede the definitions under Addendum II. The left side lists  
distinct scalar dummy names, and the right side is an expression without  
subscripted variables. Dummies follow ordinary variable mode rules and have  
call-local scope. Other names in the body refer to current program variables.  
An actual argument may itself be an expression with subscripted variables. A  
definition can call system functions and earlier definitions. Evaluate actual  
arguments in the caller, then evaluate the body with its own dummy values and  
convert the result to the mode specified by the function name.  
[IBM Addendum II](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Addenda_to_FORTRAN_Prog_Ref_Manual.pdf#page=1)  
·  
[April primer example](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Intro-Section_II.pdf#page=14)  

The adapted GXXF deck requires SQRTF. IBM’s April 24, 1957 shipment letter  
lists the floating-to-floating SHARE routine CL SQR3 under that name. The  
interpreter computes the nonnegative square root in the 27-bit floating model  
and reports a runtime error for a negative input. These rules define the host  
implementation of the routine. The April tape routine’s rounding and  
negative-argument behavior remain unverified. The interpreter reports  
unavailable tape functions by name.  
[IBM shipment letter](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Backus_to_Greenstadt-1957_04_24.pdf#page=2)  

## 8. Release criteria

Release verification covers successful and failing decks, stream failures, and  
repeated runs. Expected records come from independent calculations or  
surviving historical evidence. The release documentation records the supported  
language, host limits, numerical conventions and evidence gaps.  
[Verification commands](verification.md#run-the-checks)  
