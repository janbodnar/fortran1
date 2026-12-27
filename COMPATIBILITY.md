# Compatibility decisions

These decisions define the Linux interpreter contract. Source IDs refer to
the [evidence register](CONFORMANCE.md).

| ID | Decision and rationale | Test |
| --- | --- | --- |
| D-CARD | Read LF or CRLF and accept a final unterminated line. Treat absent columns on short cards as blanks. Reject cards longer than 80 bytes and require printable ASCII, including in comments and identification fields. Apply Appendix A's source character repertoire to active fields, with `$` permitted in FORMAT Hollerith text. Ignore comment text, identification fields, and cards blank in columns 1–72. These ignored cards leave any pending statement open. Ignore blanks among label digits. Diagnose orphan continuations and a label on a continuation. Treat any admissible source punch other than blank or zero in column 6 as continuation. Preserve physical positions. | T-CARD |
| D-CLI | Build fortran1. Use run with one source path, stdin for data, stdout for printer records and stderr for diagnostics. Exit 0 on normal STOP, 1 on source, execution or I/O failure, 2 on usage errors. File EOF ends the source deck, corresponding to the tape boundary in M PDF 10. | T-SUM, T-IO |
| D-PRINT | Preserve the first control character and field padding. Write one LF per record. Process no physical paper motion. This exposes the logical record for exact comparison. | T-SUM, T-IO |
| D-HALT | Keep an octal STOP operand separate from exit status. Batch 5 determines whether to expose it. Treat exhausted data input as a runtime error, replacing the operator intervention described in O. | T-CTRL, T-IO |
| D-FIX | Parse magnitudes up to 32767. Use signed Go integers with widened calculation. After each primitive operation retain the sign and reduce the magnitude modulo 32768. Divide by truncating toward zero. Canonicalize zero and diagnose division by zero or a read of an undefined variable. Per-operation reduction, left-to-right grouping at equal precedence and canonical zero are source-interpreter choices where optimized 704 code can differ. This defines 32767+1 as 0, -32767-2 as -1, and -7/2 as -3. | T-FIX |
| D-DO | Initial subset accepts constant bounds with 1 ≤ start ≤ limit ≤ 32767, step one, and disjoint forward ranges ending at CONTINUE. Reject assignments to the active index in the range. On normal exit mark the index undefined until reassigned. Later Batch 5 cases cover transfers and nested control. | T-PARSE, T-SUM, T-CTRL |
| D-FLOAT | Target normalized 704 values with 27 bits of significand precision and the documented 704 exponent range. Batch 7 will fix the representation, rounding points, exceptional behavior and tolerance per operation from cited examples. No bit-exact claim is made for host library functions. | T-FLOAT |
| D-ARRAY | Check bounds and allocation arithmetic in the host to diagnose invalid accesses. | T-ARRAY |
| D-FORMAT | For initial I format accept widths 1–120, the documented line-size bound. Right-align with blanks and a minus sign for negative values. Diagnose field overflow before emitting the record. The overflow diagnostic is host policy. Batch 8 handles richer termination and guards non-consuming format cycles. | T-FIX, T-IO |
| D-LIB | Implement evidenced names and modes. Report unavailable routines by name. Record approximation and domain handling separately for each routine. | T-FUNC |
