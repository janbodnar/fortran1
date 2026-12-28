# Historical evidence register

The project targets FORTRAN 4-1-4-1, the first IBM 704 release. PDF page  
numbers below are one-based and include cover sheets.  

| ID | Source | Use |
| --- | --- | --- |
| M | [IBM programmer’s reference manual, October 15, 1956](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf) | Baseline language, machine conventions and worked examples |
| H | [IBM 704 Manual of Operation](https://www.ibiblio.org/apollo/Documents/IBM704ElectronicDataProcessingMachineManualOfOperation.pdf#page=8) | PDF 8 describes the floating word. PDF 11 and 21–23 describe the indicators and floating instructions. PDF 37 describes the drums |
| A | [IBM addenda and appended correction, undated surviving copy](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Addenda_to_FORTRAN_Prog_Ref_Manual.pdf) | Amendments II–XIII and corrected FORMAT termination |
| P1 | [Introductory Programmer’s Manual, Section I, March 20, 1957](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Intro-Section_I.pdf) | Introductory language and examples |
| P2 | [Introductory Programmer’s Manual, Section II, April 10, 1957](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Intro-Section_II.pdf) | Statement-function example and placement rules, PDF 14–15 |
| P3 | [Introductory Programmer’s Manual, Section III, June 7, 1957](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Intro-Section_III.pdf#page=14) | Corroborates scale factors, Hollerith fields and multi-record examples |
| P | [Programmer’s Primer, Form 32-0306, 1957](https://archive.computerhistory.org/resources/text/Fortran/102665486.05.01.acc.pdf) | Bound instructional edition. Use the dated sections to establish chronology |
| O | [Preliminary Operator’s Manual, April 1957](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Prelim_Oper_Man-1957_04_07.pdf) | PDF 4–5 describes printer, EOF stops and the tape librarian |
| L | [Backus to Greenstadt, April 24, 1957](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Backus_to_Greenstadt-1957_04_24.pdf) | PDF 1–2 identifies the release, mailed documents and shipped library |
| D | [CHM FORTRAN archive and documentation catalogue](https://softwarepreservation.computerhistory.org/FORTRAN/index.html#documentation) | Edition dates, surviving sources and subsequent releases |
| F | [Fran Allen’s technological review of FORTRAN](https://softwarepreservation.computerhistory.org/FORTRAN/paper/Allen-technological_review_FORTRAN-1982.pdf) | History of the optimizing compiler |

## Findings

| Topic | Evidence and conclusion | Verification |
| --- | --- | --- |
| Source cards | M PDF 9–10 and 51. Columns 1–5 give an optional statement number on the initial card. Column 6 blank or zero starts a statement. A nonblank, nonzero punch denotes continuation. IBM recommends numbering 1–9. One initial card plus at most nine continuations. Column-1 C is a comment. Columns 73–80 are ignored. Blanks in statements are ignored outside counted text. | T-CARD, D-CARD |
| Deck end | M PDF 10 calls for an EOF mark after the last source card on BCD tape. A VIII requires the last executable statement to stop or transfer. O PDF 4 separately describes runtime card-input EOF. | T-PARSE, T-CTRL, T-IO |
| Names and numbers | M PDF 11–12. Fixed names begin I through N and contain up to six alphanumerics. Unsigned fixed constants have one to five decimal digits and value below 32768. The manual permits unsigned fixed constants as statement numbers. | T-PARSE, T-FIX |
| Expressions and assignment | M PDF 16–18. Group multiplicative operators before additive operators and associate equal precedence leftward. An unparenthesized right operand cannot begin with a sign. An arithmetic formula replaces its destination. A IV clarifies fixed-to-floating assignment, while A XII expands exponent cases. | T-PARSE, T-FIX, T-FLOAT |
| Fixed arithmetic | M PDF 41 gives arithmetic modulo 32768. M PDF 42 documents signed magnitude for fixed quantities and notes compiler reordering. The source-level rules do not determine exact intermediate truncation for every compiled expression. | T-FIX, D-FIX |
| Floating arithmetic and conversion | M PDF 11–12 and 16–18 gives decimal constants, same-mode arithmetic, and floating-to-fixed truncation. A IV specifies fixed arithmetic before fixed-to-floating conversion. H PDF 8 gives the 27-bit fraction and the characteristic biased by 128. H PDF 21–23 describes the register operations and machine indicators. The source-level rounding and exception choices are specified in D-FLOAT. | T-FLOAT |
| Powers | M PDF 16–17 places exponentiation first, excludes unparenthesized chains and requires a fixed exponent for a fixed base. The scans of A XII on PDF 5–6 give repeated multiplication for literal exponents 1–7, squaring and reciprocal for other fixed exponents, and magnitude of the base for floating exponents. A XII returns zero for a zero base with a nonpositive exponent and for a fixed base of magnitude greater than one with a negative fixed exponent. | T-FLOAT |
| DO and CONTINUE | M PDF 22–25 permits constants and fixed scalar variables as parameters, default step one, nested ranges with shared inclusive terminals, and transfers out. Terminal transfers bypass DO sequencing. A V qualifies exit-and-return by the absence of an intervening DO header or terminal. A VII requires the first statement in the range to be executable. M PDF 43–44 describes when an optimized storage cell retains its old contents or holds the first value past the limit after normal exit. The interpreter follows M PDF 24’s general source-level undefined-index rule. A XIII explicitly gives an undefined subscript index after normal exit and the current value after a transfer exit. | T-PARSE, T-SUM, T-CTRL |
| Arithmetic IF and GO TO | M PDF 19–20 specifies direct transfers and selection by the arithmetic expression’s sign. M PDF 19–20 also defines ASSIGN and the assigned and computed GO TO. A VI restricts the targets of an assigned GO TO inside a DO nest. M PDF 50 shows return from an outside routine directly to a shared terminal. | T-CTRL |
| READ, PRINT and FORMAT | M PDF 26–31 and 33. READ and PRINT transfer ordered lists using I, F, and E fields. Implied DOs can nest. Earlier input items can define subsequent subscripts or bounds. Hollerith fields preserve spaces and can be replaced by READ. Multi-record formats use slash and revert to the last group or the beginning. A PDF 7 corrects A X by allowing the format end to terminate I/O when the items are exhausted. The first printer record character supplies carriage control. | T-SUM, T-IO, D-PRINT |
| PUNCH and decimal tapes | M PDF 28 gives the longest unit records, 72 characters for a card and 120 for a printed line or a BCD tape record. M PDF 32–34 defines PUNCH, READ INPUT TAPE and WRITE OUTPUT TAPE, with units 1 through 10 and the HALT at an end of file. M PDF 31 applies carriage control only to PRINT and to tapes written for printing. M PDF 36 defines END FILE, REWIND and BACKSPACE. | T-IO, T-DECK, D-PUNCH, D-TAPE |
| Binary tapes and drums | M PDF 34–35 defines READ TAPE, WRITE TAPE, READ DRUM and WRITE DRUM. One tape statement transfers one record. A short list leaves the rest of the record, and READ TAPE without a list skips a record or a file mark. A drum has locations 0 through 2047, and its list holds only names without subscripts, with arrays in natural order. M PDF 44–45 limits tape lists for reasons of timing. H PDF 37 gives eight logical drums of 2,048 words and an 11-bit address counter that continues from 2047 at 0. | T-IO, T-DECK, D-WORD, D-DRUM |
| STOP | M PDF 22 displays an octal number in the address field of the storage register and terminates. The number is zero if omitted. | T-SUM, T-CTRL, D-HALT |
| Console | M PDF 20–21 defines SENSE LIGHT and the two sense tests. Testing a light turns it off. M PDF 21 defines PAUSE, which displays an octal number and resumes at the next statement when the operator presses START. A VIII excludes PAUSE as the last executable statement. | T-CTRL, D-PAUSE, D-SENSE |
| Overflow and divide check | M PDF 21 defines the three IF statements. Each goes to its first label if the trigger is on and turns it off. H PDF 11 describes the indicators, and H PDF 23 tabulates the ones that floating instructions turn on. Neither M nor A states the value stored after such an event. | T-FLOAT, T-CTRL, D-TRIGGER |
| FREQUENCY | M PDF 39–40 describes estimates that guided the assignment of index registers and lists the statements that take them. A XI removes PAUSE from that table. | T-CTRL, D-FREQ |
| Arrays | M PDF 12–13 and 37. DIMENSION must precede the first use of each array. Each array has one to three axes with unsigned fixed-point extents. A subscript is a constant or one fixed scalar with an optional constant multiplier and displacement. The first index varies fastest as 704 addresses decrease. A IX amends the whole-array formatted I/O shorthand in M PDF 27 to traverse that sequence in reverse. | T-ARRAY, T-IO, D-ARRAY |
| EQUIVALENCE | M PDF 38–39. Each pair of parentheses names two or more quantities that share a location. A single number p after a name means the p-th location from the start of the variable or array, and 1 if omitted. The statement may stand anywhere. M PDF 42 gives the fixed-point word as a sign and a magnitude in the decrement field, with zeros elsewhere. H PDF 8 gives the floating-point word. | T-ARRAY, D-EQUIV |
| Built-ins | M PDF 15 documents the baseline 14. A III adds FLOATF, XFIXF, SIGNF and XSIGNF. L PDF 1 lists the addenda among the initial shipment materials. All 18 signatures are implemented. The table scan confirms the numeric suffixes 0 and 1 and the ≥2 extrema arity. The letter does not identify a revision of the surviving addenda or demonstrate the executable behavior of each entry. | T-FUNC |
| Statement functions | A II and dated P2 PDF 14–15 both document them around release. The interpreter follows A II by requiring definitions before the first executable statement. Definitions use distinct scalar dummies, current free variables, and references to earlier definitions. P2 gives the earlier placement rule of putting definitions first. | T-FUNC |
| Tape library | L PDF 2 lists seven shipped floating-to-floating functions from six routines. SINF, COSF, EXPF, ATANF, LOGF, SQRTF and TANHF. The interpreter implements SQRTF for the adapted GXXF example. The letter identifies its SHARE source as CL SQR3 and float-to-float signature. D-LIB specifies the interpreter domain and precision. | T-FUNC, D-LIB |
| Historical example programs | M PDF 48–50 supplies the largest-value deck, its print-wheel layout, and a binary-tape fragment for symmetric off-diagonal entries. P2 PDF 14 supplies the GXXF fragment. T-DECK checks their adaptations with independently derived data and outputs. The October largest-value original also runs unchanged. The symmetry fragment is rejected at its placeholder MORE PROGRAM. | T-DECK |

## Evidence limits

The release claim covers the 32 statement types of M Appendix B, statement  
functions, the 18 built-ins and SQRTF, under the Linux conventions in [compatibility decisions](compatibility.md). Its executable  
checks use independently derived expected records and the surviving listings  
and format descriptions.  
[Acceptance and coverage audit](verification.md#run-the-checks)  

- The April shipment letter lists addenda, and the project follows the  
  surviving copy including the appended FORMAT correction. The specific  
  revision shipped and the correction’s distribution date are unverified.  
- The arithmetic model specifies evaluation order, rounding and failures at  
  source level. The overflow and divide check triggers follow source-level  
  results under D-TRIGGER. The console, the punch, the tapes and the drums are  
  modeled by their effect on a program, as D-SENSE, D-PAUSE, D-PUNCH, D-TAPE and  
  D-DRUM describe. Instruction execution, compiler optimization, device timing  
  and hardware faults are outside the interpreter’s scope. Bit-level behavior  
  against an April compiler and the CL SQR3 tape routine remains unverified.  
- The available listings document the example algorithms and print layout.  
  Exact April compiler printer equivalence remains unverified. The  
  [deck inventory](deck-inventory.md) identifies project-supplied data, source  
  adaptations and the separate modern compiler comparison.  

## Statement inventory

The table covers all 32 entries in M Appendix B (PDF 52) and the function  
definition in A II. None is deferred.  

| Statements | Disposition |
| --- | --- |
| Arithmetic formula, DO, CONTINUE, bare and numbered STOP, FORMAT, PRINT | Implemented. The [specification](specification.md) covers arithmetic modes, DO control, and formatted output |
| Direct GO TO, arithmetic IF | Implemented, with fixed- and floating-point expressions in arithmetic IF |
| Assigned GO TO, ASSIGN, computed GO TO | Implemented under D-SWITCH |
| SENSE LIGHT, IF (SENSE LIGHT), IF (SENSE SWITCH), PAUSE | Implemented under D-SENSE and D-PAUSE |
| IF ACCUMULATOR OVERFLOW, IF QUOTIENT OVERFLOW, IF DIVIDE CHECK | Implemented under D-TRIGGER |
| READ | Implemented with a separate formatted data stream |
| PUNCH | Implemented under D-PUNCH |
| READ INPUT TAPE, WRITE OUTPUT TAPE, END FILE, REWIND, BACKSPACE | Implemented under D-TAPE |
| READ TAPE, WRITE TAPE | Implemented under D-WORD and D-TAPE |
| READ DRUM, WRITE DRUM | Implemented under D-WORD and D-DRUM |
| DIMENSION | Implemented for fixed- and floating-point arrays |
| EQUIVALENCE | Implemented under D-EQUIV |
| FREQUENCY | Checked and otherwise ignored under D-FREQ |
| Statement function | Implemented |

The six deferred April tape-library functions are SINF, COSF, EXPF, ATANF,  
LOGF and TANHF. SQRTF is available under D-LIB.  
