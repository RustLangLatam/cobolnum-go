      * OCCURS 0 TO n at the end of the record, with a nested element group.
       01 ZE-REC.
          05 ZE-N           PIC 9.
          05 ZE-T OCCURS 0 TO 3 TIMES DEPENDING ON ZE-N.
             10 ZE-A        PIC X(4).
             10 ZE-G.
                15 ZE-B     PIC S9(3) COMP-3.
                15 ZE-C     PIC 9(2).
