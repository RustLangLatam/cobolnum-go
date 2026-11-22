"""Writes testdata/python_codecs.json: the byte-to-code-point tables of the
CPython standard codecs that overlap the supported pages. The library test
compares its generated tables with this file, an implementation independent of
both ICU and golang.org/x/text.

Run from the ebcdic directory: python3 -I internal/gen/pycheck.py
"""
import json
import sys

CODECS = {37: "cp037", 273: "cp273", 500: "cp500", 1140: "cp1140"}

pages = {}
for ccsid, name in CODECS.items():
    pages[str(ccsid)] = [ord(bytes([b]).decode(name)) for b in range(256)]

doc = {"python": sys.version.split()[0], "codecs": CODECS, "pages": pages}
with open("testdata/python_codecs.json", "w") as f:
    json.dump(doc, f, separators=(",", ":"), sort_keys=True)
    f.write("\n")
