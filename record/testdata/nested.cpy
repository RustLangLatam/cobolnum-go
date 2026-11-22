       01 ORD-REC.
          05 HDR.
             10 H-ID        PIC 9(6).
             10 H-DATE.
                15 D-YY     PIC 9(4).
                15 D-MM     PIC 99.
                15 D-DD     PIC 99.
             10 FILLER      PIC X(3).
          05 CUST.
             10 C-NAME      PIC X(12).
             10 C-ADDR.
                15 A-LINE1  PIC X(10).
                15 A-ZIP    PIC 9(5).
          05 SHIP.
             10 C-NAME      PIC X(12).
             10 A-ZIP       PIC 9(5).
          05 TOTAL          PIC S9(9)V99 COMP-3.
          05 FILLER         PIC X(2).
