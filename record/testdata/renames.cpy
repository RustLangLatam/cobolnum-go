       01 REN-REC.
          05 N-A            PIC X(3).
          05 N-B            PIC 9(3).
          05 N-C            PIC X(2).
       66 N-AB RENAMES N-A THRU N-B.
       66 N-BC RENAMES N-B THRU N-C.
       66 N-ONE RENAMES N-B.
