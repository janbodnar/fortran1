# Historical FORTRAN I glossary

These terms describe IBM 704 FORTRAN I and the conventions used to run its  
examples on Linux.  

## Cards and decks

**Punched card.** A card stored characters as patterns of holes. FORTRAN I  
used column positions to distinguish parts of a source card. A card could hold  
a complete statement, part of a statement, or a comment.  
[IBM reference manual, source cards][ibm-cards]  

| Columns | Use |
| --- | --- |
| 1–5 | Optional numeric statement label. A `C` in column 1 marks a comment. |
| 6 | Blank or zero starts a statement. Another valid punch marks a continuation. |
| 7–72 | Statement text, including text on continuation cards. |
| 73–80 | Identification, such as a card sequence number. FORTRAN ignores it when reading the statement. |

**Deck.** An ordered stack of cards. A source deck carried program statements,  
and data cards carried values for a running program. IBM’s operator’s manual  
also describes loading the source from tape. In this project, a `.deck` file  
represents a source deck as one text line per card. A `.data` file represents  
input cards for `READ`.  
[IBM operator’s manual, preparing the system tape][ibm-operator]  

**Statement label.** A number in columns 1–5 by which another statement refers  
to that statement. `GO TO` uses a label as a branch destination, `DO` uses one  
to mark the end of its loop, and `READ` and `PRINT` use one to select a  
`FORMAT`. [IBM reference manual, source cards][ibm-cards]  

**Continuation card.** A card that carries more text for the preceding  
statement. The mark in column 6 links it to that statement. FORTRAN I allows  
up to nine continuation cards after the first card of a statement.  
[IBM reference manual, source cards][ibm-cards]  

## Input and printing

**FORMAT and field.** A `FORMAT` tells FORTRAN how to interpret or print the  
columns of a record. A field is the span of columns used for one value or  
piece of text. For example, `I5` uses five columns for an integer and `F7.2`  
uses seven columns for a number shown with two decimal places.  
[IBM reference manual, FORMAT][ibm-format]  

**Counted Hollerith field.** A `FORMAT` field that specifies its text by  
character count. In `12H HELLO WORLD`, the `12H` consumes the next twelve  
characters as text. Both blanks count, including the one immediately after the  
`H`. [IBM reference manual, Hollerith fields][ibm-hollerith]  

**Printer record and carriage control.** A printer record contains the  
characters for one line. Under program control, the first character directs  
paper movement. A leading blank selects single spacing, and `1` can advance  
the paper to the top of the next form. The Linux interpreter preserves that  
character and adds a newline after each record. It sends these records to  
stdout. Expected records for tests are written in Go.  
[IBM reference manual, carriage control][ibm-carriage]  

## Arithmetic and program control

**Fixed point and floating point.** FORTRAN I uses fixed-point variables for  
whole numbers and floating-point variables for values with a binary fraction  
and an exponent. Names beginning with `I` through `N` are fixed point. Other  
variable names are floating point.  
[IBM reference manual, constants and variables][ibm-variables]  

**Arithmetic IF.** A three-way branch. In `IF (I-J) 10,20,30`, control goes to  
label 10, 20, or 30 according to whether the expression is negative, zero, or  
positive. [IBM reference manual, control statements][ibm-control]  

**Console.** The operator’s desk of the 704, with lights, switches and buttons.  
A program could turn on four sense lights and test them, and test six sense  
switches that the operator set by hand. `PAUSE` and `STOP` showed a number  
there. The interpreter writes that number to stderr, and `--switch` sets the  
switches. [IBM reference manual, console statements][ibm-control]  

**Equivalence.** An arrangement in which several names share one storage cell.  
The number after a name in `EQUIVALENCE` counts cells in storage order and is  
not a subscript.  
[IBM reference manual, EQUIVALENCE](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=38)  

**Trigger.** One of three machine indicators that arithmetic turned on when a  
result was too large or too small or a divisor was zero. `IF ACCUMULATOR  
OVERFLOW`, `IF QUOTIENT OVERFLOW` and `IF DIVIDE CHECK` test a trigger and turn  
it off. The interpreter stops at such an event unless the deck tests for it.  
[IBM reference manual, control statements][ibm-control]  

**Drum.** A rotating cylinder with a magnetic surface that held 2,048 words  
in numbered locations. The interpreter provides eight drums, which start empty  
on every run.  
[IBM reference manual, READ DRUM](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=34)  

**Binary record.** A tape record that holds machine words instead of  
characters. `WRITE TAPE` writes one and `READ TAPE` reads it, both without a  
`FORMAT`.  
[IBM reference manual, WRITE TAPE](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=35)  

**Executable statement.** A statement that is a step of the program.  
`DIMENSION`, `EQUIVALENCE`, `FORMAT` and `FREQUENCY` are non-executable. They  
only describe something, and a branch cannot use their labels.  
[IBM reference manual, sequencing](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=25)  

**Computed and assigned GO TO.** `GO TO (10,20,30),I` selects a label by its  
position in the list. `ASSIGN 20 TO N` stores a label, and `GO TO N,(10,20)`  
goes to the label stored last. A stored label is not a number.  
[IBM reference manual, control statements][ibm-control]  

**Tape unit and end-of-file mark.** A program used up to ten magnetic tapes,  
numbered from 1. A tape is a sequence of records and end-of-file marks. `END  
FILE` writes a mark, `REWIND` goes to the start, and `BACKSPACE` goes back one  
record. The interpreter keeps the tapes in memory for one run.  
[IBM reference manual, END FILE](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=36)  

**Word.** One storage location of the 704, with 36 bits. It holds one  
fixed-point or floating-point number. A word does not show which of the two  
modes it has.  
[IBM 704 Manual of Operation](https://www.ibiblio.org/apollo/Documents/IBM704ElectronicDataProcessingMachineManualOfOperation.pdf#page=8)  

**Labeled DO and CONTINUE.** In `DO 10 I=1,5`, the loop includes the statement  
labeled 10. A labeled `CONTINUE` supplies an endpoint that does no arithmetic  
or data transfer. [IBM reference manual, DO and CONTINUE][ibm-do]  

**Implied DO.** A loop written inside an input or output list. In  
`PRINT 20,(IA(I),I=1,4)`, the list visits the first four elements of `IA`, and  
`FORMAT` 20 controls how they are printed.  
[IBM reference manual, input and output lists][ibm-lists]  

**Statement function.** A function defined by a single source statement, such  
as `AREAF(X,Y) = X*Y`. The interpreter accepts these definitions before the  
first executable statement.  
[IBM introductory manual, statement functions][ibm-functions]  

**System tape and library routine.** The system tape held the FORTRAN system  
and could hold library routines. IBM’s April 1957 shipment included a  
square-root routine callable as `SQRTF`. The project supplies its own  
implementation of that routine.  
[IBM operator’s manual, system tape][ibm-operator] ·  
[IBM shipment letter, library routines][ibm-shipment]  

## Project deck directories

- `testdata/historical/` contains transcriptions of IBM examples and  
  fragments.  
- `testdata/adapted/` contains versions adjusted to run in the interpreter.  
- `testdata/original/` contains decks written for this project.  
- `testdata/negative/` contains decks that exercise error reporting.  

See the [deck inventory](deck-inventory.md) for the sources and adaptations,  
or run the [27 examples](examples.md).  

[ibm-cards]: https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=9
[ibm-operator]: https://softwarepreservation.computerhistory.org/FORTRAN/manual/Prelim_Oper_Man-1957_04_07.pdf#page=2
[ibm-format]: https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=28
[ibm-hollerith]: https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=30
[ibm-carriage]: https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=31
[ibm-variables]: https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=12
[ibm-control]: https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=20
[ibm-do]: https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=23
[ibm-lists]: https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=27
[ibm-functions]: https://softwarepreservation.computerhistory.org/FORTRAN/manual/Intro-Section_II.pdf#page=14
[ibm-shipment]: https://softwarepreservation.computerhistory.org/FORTRAN/manual/Backus_to_Greenstadt-1957_04_24.pdf#page=2
