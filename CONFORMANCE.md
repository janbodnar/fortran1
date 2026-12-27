# Historical evidence register

Batch 1 targets FORTRAN 4-1-4-1, the first IBM 704 release. PDF page
numbers below are one-based and include cover sheets.

| ID | Source | Use |
| --- | --- | --- |
| M | [IBM programmer’s reference manual, October 15, 1956](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf) | Baseline language, machine conventions and worked examples |
| A | [IBM addenda and appended correction, undated surviving copy](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Addenda_to_FORTRAN_Prog_Ref_Manual.pdf) | Amendments II–XIII and corrected FORMAT termination |
| P1 | [Introductory Programmer’s Manual, Section I, March 20, 1957](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Intro-Section_I.pdf) | Introductory language and examples |
| P2 | [Introductory Programmer’s Manual, Section II, April 10, 1957](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Intro-Section_II.pdf) | Statement-function example and placement rules, PDF 14–15 |
| P | [Programmer’s Primer, Form 32-0306, 1957](https://archive.computerhistory.org/resources/text/Fortran/102665486.05.01.acc.pdf) | Bound instructional edition. Use the dated sections to establish chronology |
| O | [Preliminary Operator’s Manual, April 1957](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Prelim_Oper_Man-1957_04_07.pdf) | PDF 4–5 describes printer, EOF stops and the tape librarian |
| L | [Backus to Greenstadt, April 24, 1957](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Backus_to_Greenstadt-1957_04_24.pdf) | PDF 1–2 identifies the release, mailed documents and shipped library |
| D | [CHM FORTRAN archive and documentation catalogue](https://softwarepreservation.computerhistory.org/FORTRAN/index.html#documentation) | Edition dates, surviving sources and subsequent releases |

## Findings

| Topic | Evidence and conclusion | Verification |
| --- | --- | --- |
| Source cards | M PDF 9–10 and 51. Columns 1–5 give an optional statement number on the initial card. Column 6 blank or zero starts a statement. A nonblank, nonzero punch denotes continuation. IBM recommends numbering 1–9. One initial card plus at most nine continuations. Column-1 C is a comment. Columns 73–80 are ignored. Blanks in statements are ignored outside counted text. | T-CARD, D-CARD |
| Deck end | M PDF 10 calls for an EOF mark after the last source card on BCD tape. A VIII requires the last executable statement to stop or transfer. O PDF 4 separately describes runtime card-input EOF. | T-PARSE, T-IO |
| Names and numbers | M PDF 11–12. Fixed names begin I through N and contain up to six alphanumerics. Unsigned fixed constants have one to five decimal digits and value below 32768. The manual permits unsigned fixed constants as statement numbers. | T-PARSE, T-FIX |
| Expressions and assignment | M PDF 16–18. Group multiplicative operators before additive operators and associate equal precedence leftward. An unparenthesized right operand cannot begin with a sign. An arithmetic formula replaces its destination. A IV clarifies fixed-to-floating assignment, while A XII expands exponent cases. | T-PARSE, T-FIX, T-FLOAT |
| Fixed arithmetic | M PDF 41 gives arithmetic modulo 32768. M PDF 42 documents signed magnitude for fixed quantities and notes compiler reordering. The source-level rules do not determine exact intermediate truncation for every compiled expression. | T-FIX, D-FIX |
| DO and CONTINUE | M PDF 22–25 and 43–44. The initial DO uses fixed scalar index, unsigned bounds, default step one and an inclusive terminal. CONTINUE advances sequencing and can serve as the terminal. A V–VIII and XIII add transfer, entry and index qualifications. | T-PARSE, T-SUM, T-CTRL |
| PRINT, FORMAT and STOP | M PDF 22, 27–31 and 33. PRINT takes a FORMAT label and a list of variables. I fields right-align decimal integers. The first record character supplies carriage control. A PDF 7 corrects A X by allowing the format end to terminate I/O when no items remain. Bare STOP displays zero at the console and terminates. | T-SUM, T-IO, D-PRINT |
| Arrays | M PDF 13 and 27. Subscripts begin at one and the first varies fastest in storage. A IX amends whole-array I/O shorthand to traverse in reverse storage order. Leave explicit list order and storage layout intact. | T-ARRAY, T-IO |
| Built-ins | M PDF 15 documents the baseline 14. A III adds FLOATF, XFIXF, SIGNF and XSIGNF. L PDF 1 lists the addenda among the initial shipment materials. Target all 18 on documentary evidence. The letter does not identify a revision of the surviving addenda or demonstrate the executable behavior of each entry. | T-FUNC |
| Statement functions | A II and dated P2 PDF 14–15 both document them around release. Include them in Batch 9. P2 says they come first in the program, while A II sets the latest position before the first executable statement. Use A II for placement and verify mixed ordering against compiled evidence if available. | T-FUNC |
| Tape library | L PDF 2 lists seven shipped floating-to-floating functions from six routines. SINF, COSF, EXPF, ATANF, LOGF, SQRTF and TANHF. Add only those needed by the selected decks and check each domain against the documented routine. | T-FUNC, D-LIB |

The appended correction to A X governs the project’s formatted I/O. Its
precise distribution date is unverified. No April compiler run or bit-level
arithmetic comparison was performed. For later implementation, Batch 5 owns
ambiguous DO entry and post-loop state, Batch 7 owns exact floating-point
rounding and exception behavior, Batch 8 owns device-independent FORMAT edge
cases, and Batch 9 owns scan confirmation of extrema names and arity, conversion
boundaries and function behavior against dated executable evidence.

## Statement inventory

The forms below cover the 32 entries in M Appendix B (PDF 52) and the function
definition in A II. Bare and numbered STOP are listed separately to show scope.

| Statements | Disposition |
| --- | --- |
| Arithmetic formula, DO, CONTINUE, bare STOP, FORMAT, PRINT | Batches 3–4, initial forms. Extend arithmetic in 6–7, control in 5 and I/O in 8 |
| Direct GO TO, arithmetic IF | Batch 5, floating IF expression in Batch 7 |
| Assigned GO TO, ASSIGN, computed GO TO, numbered STOP | Batch 5 owns the selection and rules. Required for historical candidates only when selected |
| SENSE LIGHT, IF (SENSE LIGHT), IF (SENSE SWITCH), IF ACCUMULATOR OVERFLOW, IF QUOTIENT OVERFLOW, IF DIVIDE CHECK, PAUSE | Deferred console and machine-state operations |
| READ | Batch 8, formatted card stream |
| PUNCH, READ INPUT TAPE, WRITE OUTPUT TAPE, READ TAPE, READ DRUM, WRITE TAPE, WRITE DRUM, END FILE, REWIND, BACKSPACE | Deferred peripheral operations |
| DIMENSION | Batch 6 |
| EQUIVALENCE | Deferred storage association |
| FREQUENCY | Deferred compiler hint. Historical adaptations may omit it with a recorded justification |
| Statement function | Batch 9 |
