      * Every elementary usage: DISPLAY with each sign form, P scaling,
      * COMP, COMP-5, COMP-3, floating point, text.
       01 FLAT-REC.
          05 F-U9        PIC 9(5).
          05 F-S9        PIC S9(7).
          05 F-S9V       PIC S9(5)V99.
          05 F-SLS       PIC S9(4) SIGN IS LEADING SEPARATE CHARACTER.
          05 F-STS       PIC S9(4) SIGN IS TRAILING SEPARATE.
          05 F-SL        PIC S9(6) SIGN IS LEADING.
          05 F-PP        PIC 9(3)PP.
          05 F-PL        PIC SVPP99.
          05 F-C1        PIC S9 COMP.
          05 F-C2        PIC S9(4) COMP.
          05 F-C4        PIC S9(9) COMP.
          05 F-C8        PIC S9(18) COMP.
          05 F-CU2       PIC 9(4) COMP.
          05 F-CU4       PIC 9(9) COMP.
          05 F-C5        PIC S9(9) COMP-5.
          05 F-C5U       PIC 9(4) COMP-5.
          05 F-P3        PIC S9(7)V99 COMP-3.
          05 F-P3E       PIC S9(8) COMP-3.
          05 F-P3U       PIC 9(5) COMP-3.
          05 F-P31       PIC S9(31) COMP-3.
          05 F-PK        PIC S9(3) PACKED-DECIMAL.
          05 F-F2        COMP-2.
          05 F-F1        COMP-1.
          05 F-X         PIC X(8).
          05 F-A         PIC A(4).
          05 F-XR        PIC X(6) JUSTIFIED RIGHT.
