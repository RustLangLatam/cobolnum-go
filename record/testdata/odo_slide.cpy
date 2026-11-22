       01 SLIDE-REC.
          05 S-N            PIC 9(2).
          05 S-ITEM OCCURS 1 TO 4 DEPENDING ON S-N PIC X(3).
          05 S-M            PIC 9(2).
          05 S-ITEM2 OCCURS 1 TO 3 DEPENDING ON S-M PIC 9(2).
          05 S-TAIL         PIC X(4).
