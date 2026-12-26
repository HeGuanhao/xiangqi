"""Independent out-of-domain check only. No PlayOK data are used for fitting.

Source: boyofans, Online Chinese Chess (Xiangqi) v2, based on PlayOK games.
https://www.kaggle.com/datasets/boyofans/onlinexiangqi/versions/2
https://creativecommons.org/licenses/by-nc-sa/4.0/
"""
import argparse
from collections import Counter, defaultdict
import csv
from io import TextIOWrapper
from pathlib import Path
import re
from zipfile import ZipFile


def notation(word):
    """Translate WXF to the same four-character tokens as prepare.py."""
    word = word.upper().replace("H", "N").replace("E", "B").replace(".", "=")
    if not re.fullmatch(r"[KABNRCP][1-9+=-][+=-][1-9]", word):
        raise ValueError("Invalid move")
    if word[1].isdigit():
        return word
    return {"+": "F", "-": "H", "=": "M"}[word[1]] + word[0] + word[2:]


def prepare(archive, output):
    stats = Counter()
    moves = defaultdict(list)
    with ZipFile(archive) as z:
        with TextIOWrapper(z.open("moves.csv"), encoding="utf-8-sig") as stream:
            for row in csv.DictReader(stream):
                n = 2*int(row["turn"]) - {"red": 1, "black": 0}[row["side"]]
                moves[row["gameID"]].append((n, notation(row["move"])))
        with TextIOWrapper(z.open("gameinfo.csv"), encoding="utf-8-sig") as stream:
            for row in csv.DictReader(stream):
                result = {"red": "R", "black": "B", "draw": "D"}[row["winner"]]
                stats[result] += 1
                pairs = sorted(moves.pop(row["gameID"], ()))
                if not pairs:
                    stats["missing"] += 1
                elif len(pairs) < 24:
                    stats["short"] += 1
                elif any(i != n for i, (n, _) in enumerate(pairs, 1)):
                    stats["incomplete"] += 1
                else:
                    # 2017 is the public dataset release year, used only to
                    # put all rows in the held-out group. No player fields.
                    line = "".join(m for _, m in pairs)
                    output.write(f"2017 {result} {line}\n")
                    stats["candidate"] += 1
    if moves or not stats["candidate"]:
        raise ValueError("Game metadata mismatch")
    print(dict(stats))


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("archive", type=Path)
    parser.add_argument("output", type=Path)
    args = parser.parse_args()
    with args.output.open("w", encoding="ascii", newline="\n") as file:
        prepare(args.archive, file)
