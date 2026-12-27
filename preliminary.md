# FORTRAN I (1957) implementation note  

## Target  

Build a Linux command-line interpreter for the FORTRAN language IBM shipped  
for the 704 in April 1957. The interpreter will support a documented subset  
first. It will power historical examples for ZetCode's existing Fortran  
series. Credit the tool in transcripts as “FORTRAN I (1957)  
reimplementation.”  

Use the released language as the target. Treat the 1954 proposal, FORTRAN II,  
and modern Fortran as comparison material. A FORTRAN II run can corroborate  
the behavior of a shared program, with the compiler version recorded.  

## Sources  

- Start with IBM's October 1956 programmer's reference manual. Cross-check  
  it against IBM's addenda and the 1957 primer before treating a rule as  
  part of the shipped release.  
  [IBM 704 FORTRAN programmer's reference manual](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf)  
  · [IBM addenda and 1957 documentation](https://softwarepreservation.computerhistory.org/FORTRAN/index.html#documentation)  
- Use the archive's surviving program decks, generated listings, and printer  
  output as test evidence. Record the date and compiler version where the  
  archive identifies them.  
  [Computer History Museum FORTRAN archive](https://softwarepreservation.computerhistory.org/FORTRAN/index.html)  
- Use Allen's review for compiler history. It describes the optimizing IBM  
  compiler, a separate undertaking from interpreting the source language.  
  [Fran Allen's review](https://softwarepreservation.computerhistory.org/FORTRAN/paper/Allen-technological_review_FORTRAN-1982.pdf)  

## First runnable milestone  

Build a small Go interpreter with `run <deck>` as its first command. Read a  
text file as a deck, with one card per line. Keep each statement's source  
position so errors can report the card and column. Start with fixed-point  
variables and expressions, assignment, a labeled `DO` with `CONTINUE`,  
`PRINT` with a labeled integer `FORMAT`, and `STOP`.  

Use this original summation deck as a candidate for the first acceptance  
test. Check its fields and statements against the IBM documents before  
treating it as a dialect fixture.  

```text  
      ISUM = 0  
      DO 10 I = 1, 5  
      ISUM = ISUM + I  
   10 CONTINUE  
      PRINT 20, ISUM  
   20 FORMAT (I5)  
      STOP  
```  

The arithmetic result is 15. Derive the exact printer record separately  
from the documented `I5` and carriage-control rules. Record how the  
interpreter maps the printer record to stdout.  

## Rules to settle early  

- Read the card fields before tokenization. The reference manual puts  
  statement labels in columns 1–5, continuation in column 6, and source in  
  columns 7–72. It gives column-1 `C` a special meaning and ignores columns  
  73–80. Verify the allowed continuation marks and deck termination rules.  
- Handle significant blanks where the manual requires them, including in  
  Hollerith text. Test the distinction between a `DO` statement and an  
  assignment with a name beginning with `DO`.  
- Use the fixed-point, floating-point, and mixed-mode rules in the IBM  
  manual. It assigns names starting with I through N to fixed point.  
  Verify arithmetic limits and overflow before choosing host  
  representations or claiming IBM 704 numerical fidelity.  
- Check `DO` entry and exit, arithmetic `IF` branches, and legal transfers  
  into or out of a loop against the manual. Translate accepted statements  
  to a sequence of instructions with resolved labels.  
- Treat formatted I/O separately from the language parser. The host can  
  supply a card deck and capture printer output through streams. Tape,  
  drum, and console hardware behavior can wait for an explicit milestone.  

## After the first program runs  

Add arithmetic `IF` and `GO TO`, then `DIMENSION`, historical subscript  
forms, floating-point arithmetic, and formatted card input. Expand formats  
and other statements according to the examples chosen for the series.  
Document unsupported features and decisions wherever the evidence leaves  
a gap.  

In the new repository, start with a short source register and tests for card  
reading. Then build the first deck end to end. Keep historical transcriptions  
separate from newly written examples and record the evidence for each  
expected result. No interpreter or project directory has been created yet.  

