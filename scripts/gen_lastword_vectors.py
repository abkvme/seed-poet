"""Writes testdata/lastword.json: BIP39 final-word vectors computed by brute
force with the reference python-mnemonic library (independent of our code).

Run: uv run --with mnemonic python scripts/gen_lastword_vectors.py
"""
import json
import random
from pathlib import Path

from mnemonic import Mnemonic

root = Path(__file__).resolve().parent.parent
m = Mnemonic("english")
words = m.wordlist
rnd = random.Random(20261201)  # fixed: test data, never a real seed

cases = []
for n in (11, 14, 17, 20, 23):
    prefixes = [["abandon"] * n, ["zoo"] * n]
    prefixes += [[rnd.choice(words) for _ in range(n)] for _ in range(3)]
    for p in prefixes:
        finals = [w for w in words if m.check(" ".join(p + [w]))]
        cases.append({"words": p, "final": finals})

out = {"source": "python-mnemonic brute force, scripts/gen_lastword_vectors.py", "cases": cases}
(root / "testdata" / "lastword.json").write_text(json.dumps(out, indent=1) + "\n")
print(len(cases), "cases", [len(c["final"]) for c in cases])
