# Deck inventory

Keep historical transcriptions, adaptations and original decks in separate
directories under testdata. Each entry needs an ID, origin, source location,
date and compiler if known, dependencies, expected result and evidence,
adaptations, status and test ID. Give adaptations their own IDs linked to
the untouched source. Record deferred examples and the reason.

| ID | Class | Origin and dependencies | Expected result | Status |
| --- | --- | --- | --- | --- |
| SUM-01 | Original | [Project brief](../preliminary.md), fixed assignment, DO, CONTINUE, PRINT, FORMAT and STOP | Sum of 1 through 5 is 15. [Record derivation](../fortran1-spec.md#4-first-acceptance-deck) | T-EVID, T-CARD, T-PARSE, and T-SUM passed. The CLI produced `20 20 20 31 35 0a`, empty stderr, and status 0 |
| NEG-01 | Original | [Batch 4 test deck](original/negative-sum.deck), same subset as SUM-01 with different bounds and field width | `0 - 3 - 4 - 5 - 6 = -18`. [Width-six record and LF](original/negative-sum.stdout) | T-FIX passed. The CLI produced `20 20 20 2d 31 38 0a`, empty stderr, and status 0 |
| CTRL-01 | Original | [Batch 5 test deck](original/control.deck), triangular variable bounds, shared DO terminal, arithmetic IF and temporary exit and return by direct GO TO | `1 + (2 + 4) + (3 + 6 + 9) = 25`. [Width-four record and LF](original/control.stdout) | T-CTRL passed. The CLI produced `20 20 32 35 0a`, empty stderr, and status 0 |
| ARR-01 | Original | [Batch 6 test deck](original/arrays.deck), DIMENSION, a shared DO assignment terminal, restricted subscripts and explicit element PRINT | The 2×3 matrix holds `10*J+I`. Read (1,1), (2,3) and (1,3) into a vector and print 11, 32 and 31. [Width-four records](original/arrays.stdout) | T-ARRAY passed. The CLI matched all three records with empty stderr and status 0 |
| FLOAT-01 | Original | [Batch 7 test deck](original/floating.deck), floating arrays, assignment conversions, floating exponent and arithmetic IF | Compare 3, 3.5 and 2, then print the fixed results 6, −3 and 7. [Width-five records](original/floating.stdout) | T-FLOAT passed. The CLI matched all three records with empty stderr and status 0 |
| MAX-01 | Historical candidate | [IBM largest-value example](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=48), arrays, arithmetic IF, formatted I/O | Compare maximum and printed fields against the worked example | Batch 10 adaptation candidate. Omit the FREQUENCY hint and use bare STOP unless numbered STOP is supported. Requires implied DO input and I, F, H and slash formats |
| IO-01 | Original | [Batch 8 test deck](original/formatted.deck) and [input cards](original/formatted.data). Exercises a READ-defined bound, reverse whole-array order, a nested implied DO, and I, F, E and Hollerith fields | Matrix records contain 22, 12, 21, 11 and 11, 21, 12, 22. The final record displays 1.75 and −2.5 with trailing text. [Expected printer records](original/formatted.stdout) | T-IO passed with empty stderr and status 0 |
| SYM-01 | Historical candidate | [IBM example with exit and return from a DO nest](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=50) | Records symmetric off-diagonal matrix elements | Deferred because the original writes binary tape. Candidate for a separately identified PRINT adaptation in Batch 10 |
| FUNC-01 | Historical fragment | [GXXF in IBM’s April introductory manual](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Intro-Section_II.pdf#page=14). [Transcribed formulas](historical/gxxf.fragment) | Defines G(X) and applies it to ALPHA times BETA | Fragment adapted as FUNC-01A |
| FUNC-01A | Adaptation | [Runnable GXXF deck](adapted/gxxf.deck) derived from FUNC-01. Requires statement functions and SQRTF | ALPHA = 2 and BETA = 3 give Y ≈ 108.2713818788. [Width-twelve printer record](adapted/gxxf.stdout) | T-FUNC passed with empty stderr and status 0 |
| ZET-01 | Tutorial companion | [ZetCode standards comparison](https://zetcode.com/fortran/standards/) | Match numerical results common to the historical and modern forms | Select the dataset and document changes with Batch 10. SUM-01 is the first historical-language companion |

The selected control tests use direct branches. Computed GO TO, ASSIGN,
and assigned GO TO are deferred because the current entries can run or be
adapted with the selected branches. MAX-01 uses numbered STOP in the
historical listing. Its planned adaptation uses bare STOP, so console
display of the octal operand remains deferred.

## SUM-01

Preserve the leading spaces. Labels end in column 5. The statement field
begins in column 7. The checked [source deck](original/sum.deck) and
[expected stdout](original/sum.stdout) are the fixtures for Batch 4.

```text
      ISUM = 0
      DO 10 I = 1, 5
      ISUM = ISUM + I
   10 CONTINUE
      PRINT 20, ISUM
   20 FORMAT (I5)
      STOP
```

Batch 10 records actual outcomes for the selected examples.
Keep supplied data cards and expected printer records alongside each deck.

| Card | Columns 1–5 | Column 6 | Statement field and check |
| --- | --- | --- | --- |
| 1 | Blank | Blank | ISUM is fixed point and receives zero |
| 2 | Blank | Blank | DO refers forward to 10, with I fixed and bounds 1 and 5 |
| 3 | Blank | Blank | Both operands of the addition are fixed. ISUM and I are initialized |
| 4 | 10 | Blank | CONTINUE is the inclusive terminal. The sum after its fifth execution is 15 |
| 5 | Blank | Blank | PRINT lists one fixed variable and refers forward to 20 |
| 6 | 20 | Blank | I5 consumes the one item. The FORMAT is skipped in execution sequencing |
| 7 | Blank | Blank | Bare STOP is the final executable statement |

## FUNC-01A

The adaptation preserves both formulas from FUNC-01, puts their text in
the card statement field, and assigns ALPHA and BETA before the IBM
assignment. It adds PRINT, a single F12.4 FORMAT, and bare STOP.
Substituting X = 6 gives `10.3 * (1.3 + sqrt(60.6)) + 14.7`. The
independently derived record contains four leading blanks, `108.2714`,
and LF.
