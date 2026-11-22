#!/usr/bin/env python3
"""Derives golden_ibm.jsonl: the expected DISPLAY text of every COMPUTE case of
golden.jsonl under the IBM Enterprise COBOL intermediate-results rules.

This is NOT a compiler oracle. It is an independent implementation (Python,
fractions) of the rules in IBM Enterprise COBOL for z/OS 6.4 Programming Guide
SC27-8714-03, Appendix A pp. 793-797, written separately from the Go code in
ibm.go so that a coding error in either shows up as a mismatch. A misreading of
the IBM text would be shared by both; the hand-derived table in
ibm_test.go cites the pages case by case.

Usage: python3 gen_golden_ibm.py golden.jsonl > golden_ibm.jsonl
"""
import json
import sys
from fractions import Fraction

LIMIT = 31  # ARITH(EXTEND), p. 793

EXPRS = {
    "e1": ("(A*B)+C", ()),
    "e2": ("(A/B)*C", ("B",)),
    "e3": ("((A+B)*C)-D", ()),
    "e4": ("(A*B)/C", ("C",)),
    "e5": ("A-(B*C)", ()),
    "e6": ("(A/B)+(C/D)", ("B", "D")),
}


def trunc(x, d):
    """Truncate Fraction x toward zero to d decimal places."""
    m = x * 10 ** d
    q = m.numerator // m.denominator if m >= 0 else -((-m.numerator) // m.denominator)
    return Fraction(q, 10 ** d)


def carry(i, d, dmax):
    if i + d <= LIMIT:
        return i, d
    if d <= dmax:
        return LIMIT - d, d
    if i + dmax <= LIMIT:
        return i, LIMIT - i
    return LIMIT - dmax, dmax


class V:
    def __init__(self, val, i, d):
        self.val, self.i, self.d = val, i, d


def op(kind, a, b, dmax):
    """a op b; for '/', a is the dividend (op2) and b the divisor (op1)."""
    if kind in "+-":
        i, d = max(a.i, b.i) + 1, max(a.d, b.d)
        exact = a.val + b.val if kind == "+" else a.val - b.val
    elif kind == "*":
        i, d = a.i + b.i, a.d + b.d
        exact = a.val * b.val
    else:
        i, d = a.i + b.d, max(a.d - b.d, dmax)
        exact = a.val / b.val
    ci, cd = carry(i, d, dmax)
    return V(trunc(exact, cd), ci, cd)


def parse_expr(s):
    """Tiny recursive-descent parser for the six fixed templates."""
    pos = 0

    def peek():
        return s[pos] if pos < len(s) else ""

    def atom():
        nonlocal pos
        if peek() == "(":
            pos += 1
            n = expr()
            pos += 1
            return n
        n = ("var", s[pos])
        pos += 1
        return n

    def term():
        nonlocal pos
        n = atom()
        while peek() in ("*", "/"):
            k = s[pos]
            pos += 1
            n = (k, n, atom())
        return n

    def expr():
        nonlocal pos
        n = term()
        while peek() in ("+", "-"):
            k = s[pos]
            pos += 1
            n = (k, n, term())
        return n

    return expr()


def evaluate(node, env, dmax):
    if node[0] == "var":
        return env[node[1]]
    a = evaluate(node[1], env, dmax)
    b = evaluate(node[2], env, dmax)
    return op(node[0], a, b, dmax)


def round_store(x, scale, mode):
    m = x * 10 ** scale
    sign = 1 if m >= 0 else -1
    a = abs(m)
    q = a.numerator // a.denominator
    r = a - q
    if r:
        half = r - Fraction(1, 2)
        inc = {
            "": False, "TRUNCATION": False,
            "AWAY-FROM-ZERO": True,
            "NEAREST-AWAY-FROM-ZERO": half >= 0,
            "NEAREST-EVEN": half > 0 or (half == 0 and q % 2 == 1),
            "NEAREST-TOWARD-ZERO": half > 0,
            "TOWARD-GREATER": sign > 0,
            "TOWARD-LESSER": sign < 0,
        }[mode]
        q += 1 if inc else 0
    return sign * q


def display(u, pic, neg_zero_ok=False):
    digits, scale, signed = pic["Digits"], pic["Scale"], pic["Signed"]
    s = str(abs(u)).rjust(digits, "0")
    if scale > 0:
        s = s[: len(s) - scale] + "." + s[len(s) - scale:]
    if signed:
        return ("-" if u < 0 else "+") + s
    return s


def main():
    out = []
    for line in open(sys.argv[1]):
        c = json.loads(line)
        if c["op"] not in ("COMP", "ADD", "SUB", "MUL", "DIV", "DIVZ"):
            continue
        # Single-operation statements: ADD A TO T = T+A, SUBTRACT A FROM T = T-A,
        # MULTIPLY A BY B GIVING T = A*B, DIVIDE A INTO B GIVING T = B/A (A is the
        # divisor), COMPUTE T = A / B with B = 0.
        single = {"ADD": ("T+A", ()), "SUB": ("T-A", ()), "MUL": ("A*B", ()),
                  "DIV": ("B/A", ("A",)), "DIVZ": ("A/B", ("B",))}
        tmpl, divisors = single[c["op"]] if c["op"] != "COMP" else EXPRS[c["expr"]]
        names = "ABCD"
        env, dmax_ops = {}, []
        if c["op"] in ("ADD", "SUB"):
            tp = c["t"]
            env["T"] = V(Fraction(c["tinit"] or "0"), tp["Digits"] - tp["Scale"], tp["Scale"])
        for k, o in zip(names, c["ops"]):
            p = o["pic"]
            val = Fraction(o["v"])
            env[k] = V(val, p["Digits"] - p["Scale"], p["Scale"])
            if k not in divisors:
                dmax_ops.append(p["Scale"])
        mode = c["mode"].replace("ROUNDED MODE ", "").replace("ROUNDED", "NEAREST-AWAY-FROM-ZERO") if c["mode"] else ""
        t = c["t"]
        dmax = max([t["Scale"] + (1 if c["mode"] and c["mode"].startswith("ROUNDED") and mode != "TRUNCATION" else 0)] + dmax_ops)
        if any(env[d].val == 0 for d in divisors):
            # A zero divisor never stores: the receiver keeps its value.
            old = int(Fraction(c["tinit"]) * 10 ** t["Scale"])
            out.append({"id": c["id"], "want": f"{display(old, t)}|{1 if c['se'] else 0}"})
            continue
        res = evaluate(parse_expr(tmpl), env, dmax)
        u = round_store(res.val, t["Scale"], mode)
        lim = 10 ** t["Digits"]
        se = abs(u) >= lim
        if se:
            u = (abs(u) % lim) * (1 if u >= 0 else -1)
        if not t["Signed"]:
            u = abs(u)
        old = Fraction(c["tinit"]) * 10 ** t["Scale"]
        if se and c["se"]:
            u = int(old)
        out.append({"id": c["id"], "want": f"{display(u, t)}|{1 if (se and c['se']) else 0}"})
    for o in out:
        print(json.dumps(o))


main()
