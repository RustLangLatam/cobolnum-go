       01 RED-REC.
          05 R-KIND         PIC X.
          05 R-BODY         PIC X(12).
          05 R-NUM REDEFINES R-BODY.
             10 N-A         PIC 9(5).
             10 N-B         PIC S9(5) COMP-3.
             10 N-C         PIC S9(4) COMP.
          05 R-TXT REDEFINES R-BODY.
             10 T-A         PIC X(4).
             10 T-B         PIC X(8).
          05 R-TAIL         PIC S9(4) COMP-3.
