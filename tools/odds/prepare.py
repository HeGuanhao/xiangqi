"""Extract only outcome, year and moves from the public CCPD archive (no names).

Yu-Han Tseng, Chinese Chess Practical Dataset, CC BY 4.0
https://github.com/Yvonne761/Chinese-Chess-Practical-Dataset/tree/368a47a947773dd8692c026e286dd19b6277b993
https://creativecommons.org/licenses/by/4.0/
"""
import argparse
from collections import Counter
from pathlib import Path
import re
import unicodedata
from zipfile import ZipFile

REV = "368a47a947773dd8692c026e286dd19b6277b993"
ROOT = f"Chinese-Chess-Practical-Dataset-{REV}/Dataset/對局/大師對局/"
START = "rnbakabnr/9/1c5c1/p1p1p1p1p/9/9/P1P1P1P1P/1C5C1/9/RNBAKABNR w"
LETTERS = str.maketrans("一二三四五六七八九帥將仕士相象馬車炮兵卒前中後平進退", "123456789KKAABBNRCPPFMH=+-")
RESULT = {"1-0":"R", "0-1":"B", "1/2-1/2":"D"}
MOVE = re.compile(r"(?:[KABNRCP][1-9]|[FMH][RNCP])[+=-][1-9]")


def parse(text, stats):
    fields = dict(re.findall(r'^\[(\w+) "([^"\n]*)"\]', text, re.MULTILINE))
    outcome = RESULT.get(fields.get('Result'))
    if not outcome:
        stats["unknown result"] += 1
        return
    if " ".join(fields.get("FEN", "").split()[:2]) != START:
        stats["non-standard start"] += 1
        return
    # Prefer a dated tournament, fall back to the date tag. Conservatively
    # put records with discordant dates on the later side of the split.
    years = [int(m) for k in ("Event","Date")
             for m in re.findall(r'(?<![0-9])(?:19[5-9][0-9]|20[0-2][0-9])', fields.get(k,""))]
    if not years:
        stats["undated"] += 1
        return
    body = re.sub(r'\{[^{}]*\}', '', text, flags=re.DOTALL)
    moves = []
    for raw in body.splitlines():
        line = raw.strip()
        if not line or line.startswith("[") or line in (*RESULT, "*"):
            continue
        m = re.fullmatch(r'(\d+)\.\s*(.+)', line)
        if not m or int(m[1])*2 != len(moves)+2:
            stats["invalid numbering"] += 1
            return
        pair = unicodedata.normalize("NFKC",m[2]).split()
        if pair and pair[-1] in (*RESULT, "*"):
            if pair[-1] not in ("*",fields.get("Result")):
                stats["conflicting result"] += 1
                return
            pair.pop()
        pair = [word.translate(LETTERS) for word in pair]
        if not 1 <= len(pair) <= 2 or any(not MOVE.fullmatch(x) for x in pair):
            stats["bad notation"] += 1
            return
        moves.extend(pair)
    if len(moves) < 24:
        stats["short game"] += 1
        return
    stats["candidate"] += 1
    return f"{max(years)} {outcome} {''.join(moves)}\n"


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('archive', type=Path)
    parser.add_argument('output', type=Path)
    args = parser.parse_args()
    stats = Counter()
    with ZipFile(args.archive) as z, args.output.open('w',encoding='ascii',newline='\n') as output:
        for entry in z.infolist():
            if not entry.filename.startswith(ROOT) or not entry.filename.lower().endswith('.pgn'):
                continue
            if entry.file_size > 1 << 20:
                raise ValueError("Unexpected PGN size")
            record = parse(z.read(entry).decode('cp950','replace'),stats)
            if record:
                output.write(record)
    print(dict(stats))
    if not stats["candidate"]:
        raise ValueError("No standard games found. Check archive revision and encoding.")
