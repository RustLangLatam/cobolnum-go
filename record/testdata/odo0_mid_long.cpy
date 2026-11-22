      * A table that can be empty, in the middle, with a tail longer
      * than an element.
       01 ZL-REC.
          05 ZL-N           PIC 9.
          05 ZL-T OCCURS 0 TO 3 TIMES DEPENDING ON ZL-N PIC XX.
          05 ZL-TAIL        PIC X(9).
