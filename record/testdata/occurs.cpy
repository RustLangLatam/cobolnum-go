       01 TBL-REC.
          05 T-COUNT        PIC 9(2).
          05 GRID OCCURS 3 TIMES INDEXED BY GX.
             10 G-ID        PIC 9(3).
             10 CELL OCCURS 4 TIMES ASCENDING KEY IS C-KEY
                   INDEXED BY CX.
                15 C-KEY    PIC X(2).
                15 C-AMT    PIC S9(5)V99 COMP-3.
          05 SIMPLE OCCURS 5 PIC S9(4) COMP.
          05 TXT OCCURS 3 PIC X(3).
