# FORTRAN I (1957) reimplementation

This project is a Go interpreter for the IBM 704 FORTRAN language released in
April 1957. The first Linux milestone runs the summation deck for ZetCode’s
Fortran series.

## Build and run

On Linux with Go 1.22 or later, run these commands from the repository root.

```sh
go build -o ./fortran1 ./cmd/fortran1
./fortran1 run testdata/original/sum.deck
```

Expected stdout is three spaces, `15`, and a newline.

```text
   15
```

The first space is the logical record’s printer carriage-control character.
The CLI preserves all three spaces. A successful run exits with status 0 and
empty stderr.

```sh
go test -count=1 ./...
go vet ./...
./fortran1 run testdata/original/sum.deck > sum.actual
cmp testdata/original/sum.stdout sum.actual
```

## Supported subset

The interpreter reads fixed-column source cards and supports fixed-point
and floating-point expressions, powers, and assignments to scalars and
array elements. It runs arithmetic IF in either mode, direct GO TO, labeled
DO with nesting and variable parameters, and bare STOP. DIMENSION declares
one- to three-dimensional arrays. READ and PRINT accept scalars, array
elements, whole arrays, and implied DO lists. FORMAT supports I, F, and E
fields, Hollerith text, repetition, scale factors, and multiple records.
Expressions can call IBM’s 14 baseline built-ins, four addenda built-ins,
and statement functions defined before the executable code. The implemented
master-tape routine is `SQRTF`, used in the adapted IBM `GXXF` example.
See the [compatibility decisions](COMPATIBILITY.md).

Data cards for READ come from stdin, one fixed-width record per line.
The source deck still comes from the named file. To run the formatted
I/O example and compare its logical printer records, use the data and
stdout fixtures.

```sh
./fortran1 run testdata/original/formatted.deck < testdata/original/formatted.data > formatted.actual
cmp testdata/original/formatted.stdout formatted.actual
```

Run the adapted example and compare the width-twelve record.

```sh
./fortran1 run testdata/adapted/gxxf.deck > gxxf.actual
cmp testdata/adapted/gxxf.stdout gxxf.actual
```

Source, runtime, and I/O failures use exit status 1. Usage errors use
exit status 2. Diagnostics go to stderr.

- [Implementation specification](fortran1-spec.md)
- [Work batches](batches.md)
- [Historical evidence](CONFORMANCE.md) and [host decisions](COMPATIBILITY.md)
- [Acceptance checks](docs/requirements.md) and [deck inventory](testdata/examples.md)
