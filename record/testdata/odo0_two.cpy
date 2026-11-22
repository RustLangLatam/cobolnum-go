      * Two tables that can be empty, the second counter after the first.
       01 ZT-REC.
          05 ZT-N1          PIC 9.
          05 ZT-T1 OCCURS 0 TO 2 TIMES DEPENDING ON ZT-N1.
             10 ZT-G.
                15 ZT-A     PIC X(3).
                15 ZT-B     PIC S9(3) COMP-3.
          05 ZT-N2          PIC 9.
          05 ZT-T2 OCCURS 0 TO 3 TIMES DEPENDING ON ZT-N2.
             10 ZT-C        PIC 9(2).
          05 ZT-TAIL        PIC X(2).
