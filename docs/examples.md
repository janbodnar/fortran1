# 27 runnable FORTRAN I examples

Each example is a complete fixed-column source deck for the  
[FORTRAN I interpreter](../README.md). See the [glossary](glossary.md) for  
card layout and printer terms. Build the interpreter from the repository root.  

```sh
go build -o ./fortran1 ./cmd/fortran1
```

Save one `fortran` block at a time as `example.deck`, preserving its leading  
spaces. Statement labels occupy columns 1–5, and statements begin in column 7.  
Run the deck from the repository root.  

```sh
./fortran1 run example.deck
```

Examples 17 and 18 supply data on stdin, and example 25 punches cards. The  
output blocks show exact stdout, including a leading blank for printer  
carriage control. In a FORMAT, `1H `  
supplies that blank and `I4` right-aligns an integer in four columns. Variable  
names beginning with I through N are fixed point. Other initial letters give  
floating-point variables.  

## 1. Print a greeting

A counted Hollerith field prints literal text. The count in `12H HELLO WORLD`  
includes the carriage-control blank.  

```fortran
      PRINT 10
   10 FORMAT (12H HELLO WORLD)
      STOP
```

```text
 HELLO WORLD
```

## 2. Add two integers

Assign two fixed-point variables and print their sum.  

```fortran
      I = 7
      J = 5
      K = I + J
      PRINT 10,K
   10 FORMAT (1H ,I3)
      STOP
```

```text
  12
```

## 3. Group an expression

Multiplication takes precedence over addition. Parentheses give a different  
result for the same three operands.  

```fortran
      I = 2 + 3*4
      J = (2 + 3)*4
      PRINT 10,I,J
   10 FORMAT (1H ,2I4)
      STOP
```

```text
   14  20
```

## 4. Find a quotient and remainder

Fixed-point division truncates toward zero. `XMODF` returns the fixed-point  
remainder.  

```fortran
      I = 17
      J = 5
      IQ = I/J
      IR = XMODF(I,J)
      PRINT 10,IQ,IR
   10 FORMAT (1H ,2I4)
      STOP
```

```text
    3   2
```

## 5. Find the area of a rectangle

Use floating-point variables for the dimensions. `F7.2` prints the area in a  
seven-column field with two decimal places.  

```fortran
      WIDTH = 2.5
      HEIGHT = 4.
      AREA = WIDTH*HEIGHT
      PRINT 10,AREA
   10 FORMAT (1H ,F7.2)
      STOP
```

```text
   10.00
```

## 6. Square and cube a number

The `**` operator raises a number to a power. Store each result in a variable  
before PRINT.  

```fortran
      I = 4
      ISQ = I**2
      ICUBE = I**3
      PRINT 10,ISQ,ICUBE
   10 FORMAT (1H ,2I4)
      STOP
```

```text
   16  64
```

## 7. Convert between numeric modes

Assign a floating-point value to a fixed-point variable to truncate toward  
zero. Assign the integer back to a floating-point variable to print it with a  
decimal point.  

```fortran
      X = -3.75
      I = X
      Y = I
      PRINT 10,I,Y
   10 FORMAT (1H ,I4,F7.2)
      STOP
```

```text
   -3  -3.00
```

## 8. Jump to a labeled statement

`GO TO 20` transfers control directly to the PRINT statement, skipping the  
assignment of 99.  

```fortran
      I = 7
      GO TO 20
      I = 99
   20 PRINT 10,I
   10 FORMAT (1H ,I3)
      STOP
```

```text
   7
```

## 9. Classify a number by sign

Arithmetic IF takes three labels for a negative, zero, or positive result, in  
that order. Change the initial value to `0` or `3` to try the other paths.  

```fortran
      I = -3
      IF (I) 10,20,30
   10 ISIGN = -1
      GO TO 40
   20 ISIGN = 0
      GO TO 40
   30 ISIGN = 1
   40 PRINT 50,ISIGN
   50 FORMAT (1H ,I3)
      STOP
```

```text
  -1
```

## 10. Find the larger of two integers

Branch on the difference. Equal values and a positive difference share the  
same branch.  

```fortran
      I = 8
      J = 12
      IF (I-J) 10,20,20
   10 IMAX = J
      GO TO 30
   20 IMAX = I
   30 PRINT 40,IMAX
   40 FORMAT (1H ,I3)
      STOP
```

```text
  12
```

## 11. Count by twos

The third DO parameter sets the increment. The PRINT at label 10 is the last  
statement of the loop and runs once per iteration.  

```fortran
      DO 10 I=2,8,2
   10 PRINT 20,I
   20 FORMAT (1H ,I3)
      STOP
```

```text
   2
   4
   6
   8
```

## 12. Sum the integers from 1 to 10

Accumulate a running total. `CONTINUE` supplies the labeled end of the DO  
range.  

```fortran
      ISUM = 0
      DO 10 I=1,10
      ISUM = ISUM + I
   10 CONTINUE
      PRINT 20,ISUM
   20 FORMAT (1H ,I4)
      STOP
```

```text
   55
```

## 13. Calculate a factorial

Initialize the product to one and multiply by the integers from 1 through 5.  

```fortran
      N = 5
      IPROD = 1
      DO 10 I=1,N
   10 IPROD = IPROD*I
      PRINT 20,IPROD
   20 FORMAT (1H ,I4)
      STOP
```

```text
  120
```

## 14. Print a small multiplication table

Nest two DO loops to print a record containing the two factors and their  
product for each pair.  

```fortran
      DO 20 I=1,2
      DO 10 J=1,3
      IPROD = I*J
   10 PRINT 30,I,J,IPROD
   20 CONTINUE
   30 FORMAT (1H ,3I3)
      STOP
```

```text
   1  1  1
   1  2  2
   1  3  3
   2  1  2
   2  2  4
   2  3  6
```

## 15. Fill and print an array

Declare four elements with DIMENSION. The implied DO in the PRINT list visits  
the elements from index 1 through 4 and prints them on one record.  

```fortran
      DIMENSION ISQ(4)
      DO 10 I=1,4
   10 ISQ(I) = I**2
      PRINT 20,(ISQ(J),J=1,4)
   20 FORMAT (1H ,4I4)
      STOP
```

```text
    1   4   9  16
```

## 16. Fill and print a two-dimensional array

Use one DO for each subscript. A second loop holds the row index fixed while  
an implied DO lists the columns on a single record.  

```fortran
      DIMENSION IMAT(2,3)
      DO 20 J=1,3
      DO 10 I=1,2
   10 IMAT(I,J) = 10*I + J
   20 CONTINUE
      DO 30 I=1,2
   30 PRINT 40,(IMAT(I,J),J=1,3)
   40 FORMAT (1H ,3I4)
      STOP
```

```text
   11  12  13
   21  22  23
```

## 17. Read two integers from one card

`2I3` reads two consecutive three-column fields. The sample card holds ` 12`  
and `  7`.  

```fortran
      READ 10,I,J
   10 FORMAT (2I3)
      ISUM = I + J
      PRINT 20,ISUM
   20 FORMAT (1H ,I4)
      STOP
```

```sh
printf '%s\n' ' 12  7' | ./fortran1 run example.deck
```

```text
   19
```

## 18. Convert Celsius to Fahrenheit

Read a temperature in a five-column field and use floating-point constants to  
evaluate the conversion.  

```fortran
      READ 10,CEL
   10 FORMAT (F5.1)
      FAHR = CEL*9./5. + 32.
      PRINT 20,FAHR
   20 FORMAT (1H ,F6.1)
      STOP
```

```sh
printf '%s\n' ' 20.0' | ./fortran1 run example.deck
```

```text
   68.0
```

## 19. Find the hypotenuse

Call `SQRTF` with the sum of the squares of the two shorter sides.  

```fortran
      A = 3.
      B = 4.
      C = SQRTF(A**2 + B**2)
      PRINT 10,C
   10 FORMAT (1H ,F6.2)
      STOP
```

```text
   5.00
```

## 20. Define and call a statement function

Define `AREAF` before the first executable statement, then call it with two  
different pairs of floating-point dimensions.  

```fortran
      AREAF(X,Y) = X*Y
      A = AREAF(2.,3.)
      B = AREAF(2.5,4.)
      PRINT 10,A,B
   10 FORMAT (1H ,2F7.2)
      STOP
```

```text
    6.00  10.00
```

## 21. Choose a label by number

A computed GO TO selects a label by its position in the list.  

```fortran
      DO 40 I=1,3
      GO TO (10,20,10),I
   10 PRINT 50,I
      GO TO 40
   20 PRINT 60,I
   40 CONTINUE
      STOP
   50 FORMAT (4H ODD,I3)
   60 FORMAT (5H EVEN,I3)
```

```text
 ODD  1
 EVEN  2
 ODD  3
```

## 22. Print a heading once

Testing a sense light turns it off, so only the first pass prints the heading.  

```fortran
      SENSE LIGHT 1
      DO 20 I=1,3
      IF (SENSE LIGHT 1) 10,20
   10 PRINT 30
   20 PRINT 40,I
      STOP
   30 FORMAT (7H NUMBER)
   40 FORMAT (1H ,I6)
```

```text
 NUMBER
      1
      2
      3
```

## 23. Test for a division by zero

Without `IF DIVIDE CHECK` this division would stop the run. The variable `Q`  
stays undefined, so the program does not print it.  

```fortran
      A = 12.
      B = 0.
      Q = A/B
      IF DIVIDE CHECK 10,20
   10 PRINT 30
      STOP
   20 PRINT 40,Q
      STOP
   30 FORMAT (12H NO QUOTIENT)
   40 FORMAT (1H ,F6.2)
```

```text
 NO QUOTIENT
```

## 24. Give an array element a second name

`EQUIVALENCE` puts `LAST` in the cell of the third element.  

```fortran
      DIMENSION K(3)
      EQUIVALENCE (K(3),LAST)
      DO 10 I=1,3
   10 K(I) = 5*I
      PRINT 20,LAST
   20 FORMAT (1H ,I4)
      STOP
```

```text
   15
```

## 25. Punch cards

`PUNCH` writes to the file named by `--punch`. The first column is not carriage  
control.  

```fortran
      DO 10 I=1,3
      ISQ = I*I
   10 PUNCH 20,I,ISQ
   20 FORMAT (2I3)
      STOP
```

```sh
./fortran1 run --punch cards.data example.deck
cat cards.data
```

```text
  1  1
  2  4
  3  9
```

## 26. Read a tape backward

`BACKSPACE` goes back over one record, and `READ TAPE` moves forward over it. The  
second `BACKSPACE` in the loop returns to the front of the record just read.  

```fortran
      DO 10 I=1,3
   10 WRITE TAPE 3,I
      DO 20 I=1,3
      BACKSPACE 3
      READ TAPE 3,J
      BACKSPACE 3
   20 PRINT 30,J
   30 FORMAT (1H ,I3)
      STOP
```

```text
   3
   2
   1
```

## 27. Look up a word on a drum

A drum gives any word by its location, without reading the words before it.  

```fortran
      DIMENSION K(5)
      DO 10 I=1,5
   10 K(I) = I*I
      WRITE DRUM 1,200,K
      READ DRUM 1,203,J
      PRINT 20,J
   20 FORMAT (1H ,I3)
      STOP
```

```text
  16
```
