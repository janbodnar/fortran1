# FORTRAN I (1957) reimplementation

A Go interpreter for IBM 704 FORTRAN 4-1-4-1, the April 1957 release. It runs  
all 32 statement types of IBM’s manual, statement functions and the 18  
built-in functions. Of the seven functions on the system tape, it has only  
SQRTF. It runs the examples of ZetCode’s  
[FORTRAN I tutorials](https://zetcode.com/fortran1/).  
[IBM’s programmer’s reference manual](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf)  
·  
[April 1957 operator’s manual](https://softwarepreservation.computerhistory.org/FORTRAN/manual/Prelim_Oper_Man-1957_04_07.pdf#page=1)  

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

On the IBM 704, PRINT sent output to a line printer. The first space is the  
carriage-control character. The Linux CLI preserves it and the two spaces of  
field padding on stdout, then adds a newline.  
[IBM’s description of PRINT](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=33)  

Use input redirection for a deck that reads data cards.  

```sh
./fortran1 run testdata/original/formatted.deck < testdata/original/formatted.data
```

IBM’s largest-value program from the 1956 manual runs unchanged. Its numbered  
STOP shows an octal number on the 704 console, which the CLI writes to stderr.  

```sh
./fortran1 run testdata/historical/largest.deck < testdata/adapted/largest.data
```

```text
1THE LARGEST OF THESE  15 NUMBERS IS   -0.50
STOP 77777
```

The option `--switch` puts sense switches down for the run. PAUSE writes its  
octal number to stderr and the program continues.  

```sh
./fortran1 run --switch 1 testdata/original/console.deck
```

```text
 ON
 OFF
 DOWN
PAUSE 00123
```

Overflow, underflow and division by zero stop a run with an error, unless the  
deck tests for them, for example with IF DIVIDE CHECK.  

```sh
./fortran1 run testdata/original/division.deck
```

```text
 CHECK ON
```

PUNCH writes cards to the file named by `--punch`. The ten tape units live in  
memory for one run. The options `--load-tape 3=FILE` and `--save-tape 3=FILE`  
connect a unit with a text file, one record per line.  

```sh
./fortran1 run --punch cards.data testdata/original/tape.deck
```

```text
    3
    1
```

READ TAPE and WRITE TAPE transfer machine words without a FORMAT. READ DRUM and  
WRITE DRUM do the same with eight magnetic drums, which also live in memory for  
one run.  

```sh
./fortran1 run testdata/original/words.deck
```

```text
    1.0   2.0   3.0
```

## Options

The command is `fortran1 run [options] <deck>`. Data cards come from stdin,  
printer records go to stdout, and diagnostics and console messages to stderr.  

| Option | Effect |
| --- | --- |
| `--switch 1,3` | Puts the listed sense switches down. All others are up |
| `--punch FILE` | Receives the punched cards. A deck with PUNCH needs it |
| `--load-tape N=FILE` | Fills tape unit N with the lines of a text file before the run |
| `--save-tape N=FILE` | Writes the decimal records of tape unit N to a text file after a normal STOP |

The exit status is 0 after STOP, 1 after an error in the deck or its data, and  
2 after a usage error.  

## Statements

The table lists the 32 statement types of Appendix B in  
[IBM’s manual](https://archive.computerhistory.org/resources/text/Fortran/102649787.05.01.acc.pdf#page=52).  

| Purpose | Statements |
| --- | --- |
| Calculation | arithmetic formula, such as `X = 2.*Y + 1.` |
| Transfers | GO TO, computed GO TO, assigned GO TO, ASSIGN, arithmetic IF |
| Loops | DO, CONTINUE |
| Console | STOP, PAUSE, SENSE LIGHT, IF (SENSE LIGHT), IF (SENSE SWITCH) |
| Arithmetic checks | IF ACCUMULATOR OVERFLOW, IF QUOTIENT OVERFLOW, IF DIVIDE CHECK |
| Formatted transfers | READ, PRINT, PUNCH, READ INPUT TAPE, WRITE OUTPUT TAPE, FORMAT |
| Word transfers | READ TAPE, WRITE TAPE, READ DRUM, WRITE DRUM |
| Tape control | END FILE, REWIND, BACKSPACE |
| Specifications | DIMENSION, EQUIVALENCE, FREQUENCY |

FREQUENCY is checked and then ignored, since there is no optimizing compiler.  
The tape library functions SINF, COSF, EXPF, ATANF, LOGF and TANHF are not  
available. The interpreter does not imitate the timing of the 704 or the  
machine code of IBM’s compiler.  

## Documentation

- [27 runnable FORTRAN I examples](docs/examples.md)  
- [Historical FORTRAN I glossary](docs/glossary.md)  
- [Language and interpreter specification](docs/specification.md)  
- [Historical evidence and supported statements](docs/conformance.md)  
- [Linux conventions and numerical limits](docs/compatibility.md)  
- [Deck inventory and historical provenance](docs/deck-inventory.md)  
- [Test coverage and verification commands](docs/verification.md)  
