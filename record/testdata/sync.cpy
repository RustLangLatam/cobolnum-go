       01 SYNC-REC.
          05 Y-A PIC X.
          05 Y-B PIC S9(4) COMP SYNC.
          05 Y-C PIC X.
          05 Y-D PIC S9(9) COMP SYNC.
          05 Y-E PIC X.
          05 Y-F PIC S9(18) COMP SYNC.
          05 Y-G PIC X.
          05 Y-H COMP-1 SYNC.
          05 Y-I PIC X.
          05 Y-J COMP-2 SYNC.
          05 Y-K PIC X.
          05 Y-L USAGE POINTER SYNC.
          05 Y-M PIC X.
          05 Y-N USAGE INDEX SYNC.
          05 Y-O PIC X.
          05 Y-P PIC S9(9) COMP-5 SYNC.
          05 Y-TBL OCCURS 3.
             10 Y-TX PIC X.
             10 Y-TH PIC S9(9) COMP SYNC.
