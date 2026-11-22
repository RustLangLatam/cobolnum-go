       01 ODO-REC.
          05 O-HDR          PIC X(4).
          05 O-N            PIC 9(2).
          05 O-ITEM OCCURS 1 TO 6 TIMES DEPENDING ON O-N.
             10 I-CODE      PIC X(2).
             10 I-QTY       PIC S9(3) COMP-3.
             10 I-SUB OCCURS 2 PIC 9.
