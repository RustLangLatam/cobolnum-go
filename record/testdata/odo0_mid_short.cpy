      * A table that can be empty, in the middle, with a tail shorter
      * than a nested element group.
       01 ZS-REC.
          05 ZS-N           PIC 9.
          05 ZS-T OCCURS 0 TO 3 TIMES DEPENDING ON ZS-N.
             10 ZS-G.
                15 ZS-A     PIC X(4).
                15 ZS-B     PIC 99.
          05 ZS-TAIL        PIC X.
