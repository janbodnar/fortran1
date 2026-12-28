# Deck inventory

The [test data](../testdata) includes original test decks, historical  
transcriptions and runnable adaptations. Each adaptation has its own ID and  
links back to the transcribed source.  

| ID | Class | Origin and dependencies | Expected result | Status |
| --- | --- | --- | --- | --- |
| SUM-01 | Original | [Summation deck](../testdata/original/sum.deck), fixed assignment, DO, CONTINUE, PRINT, FORMAT and STOP | Sum of 1 through 5 is 15. [Record derivation](specification.md#4-first-acceptance-deck) | T-EVID, T-CARD, T-PARSE, and T-SUM passed. The CLI produced `20 20 20 31 35 0a`, empty stderr, and status 0 |
| NEG-01 | Original | [Test deck](../testdata/original/negative-sum.deck), same subset as SUM-01 with different bounds and field width | `0 - 3 - 4 - 5 - 6 = -18`. | T-FIX passed. The CLI produced `20 20 20 2d 31 38 0a`, empty stderr, and status 0 |
| CTRL-01 | Original | [Test deck](../testdata/original/control.deck), triangular variable bounds, shared DO terminal, arithmetic IF and temporary exit and return by direct GO TO | `1 + (2 + 4) + (3 + 6 + 9) = 25`. | T-CTRL passed. The CLI produced `20 20 32 35 0a`, empty stderr, and status 0 |
| CTRL-02 | Original | [Test deck](../testdata/original/choices.deck), computed GO TO, ASSIGN and assigned GO TO inside a DO range | Indices 1 and 3 are odd and 2 is even. | T-CTRL and T-DECK passed. GNU Fortran 13.2.0 with `-std=legacy` prints the same three records |
| CON-01 | Original | [Test deck](../testdata/original/console.deck), SENSE LIGHT, both sense tests and numbered PAUSE | The first test finds light 2 on and turns it off, so the second finds it off. Switch 1 adds a third record. | T-CTRL and T-DECK passed with the switch up and down. Stderr holds `PAUSE 00123` |
| TRIG-01 | Original | [Test deck](../testdata/original/division.deck), floating division by zero and two IF DIVIDE CHECK statements | The first test finds the trigger on and turns it off, so the second goes to the bare STOP. | T-DECK passed with ` CHECK ON`, empty stderr and status 0. Without the tests, the division stops the run |
| ARR-01 | Original | [Test deck](../testdata/original/arrays.deck), DIMENSION, a shared DO assignment terminal, restricted subscripts and explicit element PRINT | The 2×3 matrix holds `10*J+I`. Read (1,1), (2,3) and (1,3) into a vector and print 11, 32 and 31. | T-ARRAY passed. The CLI matched all three records with empty stderr and status 0 |
| EQV-01 | Original | [Test deck](../testdata/original/sharing.deck), an array that shares two cells with another array, and two names for one variable | A holds 1 through 4. B starts at A(3), so B(1) replaces the 3 with 30. Y shows the 5 stored in X. | T-ARRAY and T-DECK passed with empty stderr and status 0 |
| FLOAT-01 | Original | [Test deck](../testdata/original/floating.deck), floating arrays, assignment conversions, floating exponent and arithmetic IF | Compare 3, 3.5 and 2, then print the fixed results 6, −3 and 7. | T-FLOAT passed. The CLI matched all three records with empty stderr and status 0 |
| IO-01 | Original | [Test deck](../testdata/original/formatted.deck) and [input cards](../testdata/original/formatted.data). Exercises a READ-defined bound, reverse whole-array order, a nested implied DO, and I, F, E and Hollerith fields | Matrix records contain 22, 12, 21, 11 and 11, 21, 12, 22. The final record displays 1.75 and −2.5 with trailing text. | T-IO and T-DECK passed |
| TAPE-01 | Original | [Test deck](../testdata/original/tape.deck), WRITE OUTPUT TAPE, END FILE, BACKSPACE, REWIND, READ INPUT TAPE and PUNCH | The first BACKSPACE passes the file mark and the second record 3, so the first read gives 3. The read after REWIND gives 1. One card holds both numbers. | T-DECK passed with `--punch`. Without it, the deck is refused |
| WORD-01 | Original | [Test deck](../testdata/original/words.deck), WRITE TAPE, READ TAPE with a short list, WRITE DRUM and READ DRUM | Tape gives the first two of 1, 2 and 3. The array starts at drum location 100, so location 102 holds its third element, 3. | T-DECK passed with empty stderr and status 0 |
| MAX-01 | Historical deck | IBM programmer’s reference manual, October 1956. [Source listing](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=48) · [Card transcription](../testdata/historical/largest.deck) | Find and print the largest of the N input values using the [documented print-wheel layout](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=49) | Runs unchanged with the MAX-01A data cards. The record matches MAX-01A and stderr holds `STOP 77777`. T-DECK passed |
| MAX-01A | Adaptation | [Runnable deck](../testdata/adapted/largest.deck) and [project-supplied data cards](../testdata/adapted/largest.data) exercise a READ-defined bound, reversion and mixed I, F and Hollerith fields | Largest of 15 values is −0.50. | T-DECK passed |
| SYM-01 | Historical fragment | IBM programmer’s reference manual, October 1956. [Source listing](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=50) · [Card transcription](../testdata/historical/symmetric.fragment) | Writes an ordered triple for each symmetric off-diagonal entry | Original rejected at MORE PROGRAM. The fragment uses binary tape and a placeholder for the enclosing program. See SYM-01A |
| SYM-01A | Adaptation | [Runnable deck](../testdata/adapted/symmetric.deck) and [project-supplied matrix cards](../testdata/adapted/symmetric.data). Shared DO terminal, arithmetic IF, exit and return by direct GO TO | Prints four triples in the published loop order. | T-DECK passed |
| SYM-01B | Adaptation | [Runnable deck](../testdata/adapted/symmetric-tape.deck) and [matrix cards](../testdata/adapted/symmetric-tape.data), the cards of SYM-01A. Keeps the REWIND, WRITE TAPE and END FILE of SYM-01, adds a last record with row 0, and reads the tape back | The tape returns the four triples of SYM-01A. | T-DECK passed |
| FUNC-01 | Historical fragment | [GXXF in IBM’s April 1957 introductory manual](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Intro-Section_II.pdf#page=14). [Transcribed formulas](../testdata/historical/gxxf.fragment) | Defines G(X) and applies it to ALPHA times BETA | Fragment adapted as FUNC-01A |
| FUNC-01A | Adaptation | [Runnable GXXF deck](../testdata/adapted/gxxf.deck) derived from FUNC-01. Requires statement functions and SQRTF | ALPHA = 2 and BETA = 3 give Y ≈ 108.2713818788. | T-FUNC and T-DECK passed |
| ZET-01 | Original tutorial companion | [FORTRAN I deck](../testdata/original/standards.deck) for the numerical task in [ZetCode’s standards comparison](https://zetcode.com/fortran/standards/). Uses a fixed-point array, labeled DO, and PRINT | Five rows for 1 through 5 with squares and cubes, followed by a sum of squares of 55. | T-DECK passed. Visible columns match the article’s FORTRAN 66 and Fortran 2018 programs |

T-DECK also reran SUM-01, NEG-01, CTRL-01, ARR-01, and FLOAT-01. All seventeen  
original and adapted decks matched the expected printer records byte for byte and exited  
with status 0. Stderr was empty except for the PAUSE message of CON-01. The expected records are written in the Go  
acceptance tests. [CLI acceptance tests](../cmd/fortran1/deck_test.go)  

The scanned IBM listings remain the source references. The card transcriptions  
retain original statements, labels, and significant Hollerith blanks. Ordinary  
spacing and the card margins were transcribed from the printed form. Only the  
adaptations are used for successful runs. MAX-01 also runs in its  
original form.  
[IBM largest-value listing](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=48)  
·  
[IBM symmetry listing](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=50)  

## SUM-01

Preserve the leading spaces. Labels end in column 5. The statement field  
begins in column 7. The test uses the  
[source deck](../testdata/original/sum.deck) and the  
[expected printer record](specification.md#4-first-acceptance-deck).  

```text
      ISUM = 0
      DO 10 I = 1, 5
      ISUM = ISUM + I
   10 CONTINUE
      PRINT 20, ISUM
   20 FORMAT (I5)
      STOP
```

| Card | Columns 1–5 | Column 6 | Statement field and check |
| --- | --- | --- | --- |
| 1 | Blank | Blank | ISUM is fixed point and receives zero |
| 2 | Blank | Blank | DO refers forward to 10, with I fixed and bounds 1 and 5 |
| 3 | Blank | Blank | Both operands of the addition are fixed. ISUM and I are initialized |
| 4 | 10 | Blank | CONTINUE is the inclusive terminal. The sum after its fifth execution is 15 |
| 5 | Blank | Blank | PRINT lists one fixed variable and refers forward to 20 |
| 6 | 20 | Blank | I5 consumes the one item. The FORMAT is skipped in execution sequencing |
| 7 | Blank | Blank | Bare STOP is the final executable statement |

## MAX-01A

This adaptation predates support for FREQUENCY and numbered STOP. It remains as  
a simpler deck. Remove FREQUENCY, which hints at expected execution counts, and  
use bare STOP in place of `STOP 77777`. The latter omits the original console register  
display. The scan, READ list and both FORMAT statements are unchanged. The  
project fixture sets N to 15 and covers a full 12-field card followed by a  
partial card. The inherited `DO 20 I = 2,N` uses input counts from 2 through  
999 under the interpreter’s DO rules.  
[IBM’s complete listing](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=48)  

The highest value on the first data card is −3.50. The final three values are  
−0.50, −2.25, and −0.50. The first is punched in the fixture as `-.5` with an  
explicit point and the third as `-50` with an implied point. The maximum is  
−0.50. The record starts with IBM's channel-1 control character `1`. Its  
remaining 43 columns follow the manual's visible layout, including I3 for `15`  
and F7.2 for `-0.50`. The Linux CLI adds LF.  
[IBM’s print-wheel assignment](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=49)  

## SYM-01A

Supply DIMENSION and READ for a 3×3 matrix. Read rows in written order using  
nested implied DOs. Replace REWIND, END FILE, and the unspecified continuation  
of the enclosing program with the input setup and final STOP. Replace WRITE  
TAPE with PRINT of the same fields I, J, and A(I,J). Keep the original two  
DOs, shared terminal, and branches. The fixture keeps both directions of each  
pair, following IBM’s printed listing.  
[IBM’s exit-and-return example](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=50)  

The input rows are (11, 7, 9), (7, 22, −4), and (8, −4, 33). The diagonal is  
excluded. Comparing opposite off-diagonal entries gives (1,2,7), (2,1,7),  
(2,3,−4), and (3,2,−4), in that order. Each output record starts with a blank  
control column followed by two I3 fields, one F7.2 field, and LF.  

## FUNC-01A

The adaptation preserves both formulas from FUNC-01, puts their text in the  
card statement field, and assigns ALPHA and BETA before the IBM assignment. It  
adds PRINT, a single F12.4 FORMAT, and bare STOP. Substituting X = 6 gives  
`10.3 * (1.3 + sqrt(60.6)) + 14.7`. The independently derived record contains  
four leading blanks, `108.2714`, and LF.  

## ZET-01

Use the article's range of 1 through 5. Compute the square and cube for each  
value and sum the five squares as 1 + 4 + 9 + 16 + 25 = 55. The 1957 companion  
uses a variable for the cube because PRINT lists variables, and uses a counted  
Hollerith field for the total label. Each record adds an explicit blank  
control column before the same I5 and 2I8 fields, or the same SUM label and I6  
field, as in the modern output.  
[ZetCode’s task and ground rules](https://zetcode.com/fortran/standards/)  

GNU Fortran 13.2.0 ran the article’s `squares66.f` with `-std=legacy` and  
`squares18.f90` with `-std=f2018`. Removing the first byte per record from the  
FORTRAN I output made the remaining bytes match both runs, including spacing  
and LF. This compares the shared calculation and visible columns across  
dialects.  

## Excluded historical material

SYM-01 requires binary tape  
operations and completion of the enclosing program. FUNC-01 supplies only the  
two formulas. The runnable adaptations have distinct IDs and supply the needed  
host I/O, data or enclosing statements as described above.  

The IBM examples above provide source listings and specifications for their  
results. The sources reviewed for these decks provide no preserved printer run  
with the project inputs. The CHM catalogue does identify a separate matrix  
inversion listing and run, dated approximately 1958. That record belongs to a  
different program with an unconfirmed compiler revision and was excluded from  
the selected comparisons.  
[CHM source catalogue](https://softwarepreservation.computerhistory.org/FORTRAN/index.html)  
·  
[Archived matrix inversion listing and output](https://archive.computerhistory.org/resources/text/Fortran/102679230.05.01.acc.pdf)  

The [Release checks](verification.md#run-the-checks) rebuild the executable  
and verify all runnable decks.  
