       01 CND-REC.
          05 K-STATUS       PIC X.
             88 ST-ACTIVE   VALUE "A".
             88 ST-CLOSED   VALUE "C" "X".
             88 ST-RANGE    VALUE "D" THRU "F".
          05 K-CODE         PIC 99.
             88 CD-LOW      VALUE 1 THRU 9.
             88 CD-SPECIAL  VALUE 0 20 THRU 29 99.
          05 K-AMT          PIC S9(3)V99 COMP-3.
             88 AM-NEG      VALUE -999.99 THRU -0.01.
             88 AM-ZERO     VALUE ZERO.
          05 K-NAME         PIC X(6).
             88 NM-SPACES   VALUE SPACES.
             88 NM-BOB      VALUE "BOB".
          05 K-TAB OCCURS 3 PIC 9.
             88 TB-ON       VALUE 1.
