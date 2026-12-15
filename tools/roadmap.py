"""Lee el Markdown real. No guarda una segunda copia del progreso."""
import argparse
from collections import Counter
from pathlib import Path
import re
import subprocess


ROOT = Path(__file__).resolve().parents[1]
LINE = re.compile(r"- \[([ x])\] \*\*(D\d{3}|[WM]\d{2}\.\d{2}[a-z]?)\*\* (.+)")
BLOCK = re.compile(r"### ([WM]\d{2}) · (.+)")


def parse(text):
    tasks = {}
    positions = {}
    block = "D"
    last = {"D": 0, "W": 0, "M": 0}
    sections = set()
    for number, line in enumerate(text.splitlines(), start=1):
        header = BLOCK.fullmatch(line)
        if header:
            block = header[1]
            phase = block[0]
            if block in sections or int(block[1:]) != last[phase] + 1:
                raise ValueError(f"Línea {number}: bloque repetido o salto de orden {block}")
            if phase == "W" and last["M"]:
                raise ValueError("Hay bloques web después de Android")
            last[phase] += 1
            sections.add(block)
            continue
        if not line.lstrip().startswith("- [") or re.match(r"- \[.+?\]\(", line):
            continue
        match = LINE.fullmatch(line)
        if not match:
            raise ValueError(f"Línea {number}: casilla mal formada")
        flag, key, title = match.groups()
        if key in tasks:
            raise ValueError(f"Línea {number}: ID repetido {key}")
        parent = key[:6] if key[0] != "D" else key
        section = parent.split(".")[0] if "." in parent else "D"
        if section != block:
            raise ValueError(f"Línea {number}: {key} fuera de {block}")
        index = int(parent[1:] if section == "D" else parent[-2:])
        if index != positions.get(section, 0) + 1:
            raise ValueError(f"Línea {number}: salto o desorden en {key}")
        if key == parent:
            positions[section] = index
        tasks[key] = (flag == "x", title)
    if not last["W"] or not last["M"] or set(positions) != sections | {"D"}:
        raise ValueError("Falta una fase o un bloque está vacío")
    for key in tasks:
        if len(key) == 7 and key[:-1] not in tasks:
            raise ValueError(f"Subtarea sin tarea principal: {key}")
    return tasks


def check_change(before, after, expected):
    missing = before.keys() - after.keys()
    if missing:
        raise ValueError(f"Se eliminaron IDs: {sorted(missing)}")
    changes = [key for key, (done, _) in after.items()
               if done != before.get(key, (False, ""))[0]]
    if changes != [expected] or not after[expected][0]:
        raise ValueError(f"Se esperaba cerrar solo {expected}. Cambios: {changes}")


def next_open(tasks):
    return next((key for key, (done, _) in tasks.items() if not done), None)


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--check", metavar="ID", help="Verifica el único cierre respecto a HEAD")
    parser.add_argument("--base", default="HEAD", help="Referencia anterior para --check")
    args = parser.parse_args()
    tasks = parse((ROOT / "ROADMAP.md").read_text(encoding="utf-8"))
    if args.check:
        result = subprocess.run(
            ["git", "show", "--end-of-options", args.base + ":ROADMAP.md"],
            cwd=ROOT, stdout=subprocess.PIPE, check=True,
        )
        check_change(parse(result.stdout.decode("utf-8")), tasks, args.check)
        print(f"Cierre único comprobado: {args.check}")
    totals = Counter(k[0] for k in tasks)
    closed = Counter(k[0] for k, (done, _) in tasks.items() if done)
    print(f"Completadas: {sum(closed.values())}/{len(tasks)}")
    for phase, name in (("D", "Preparación"), ("W", "Web y Go"), ("M", "Android")):
        print(f"{name}: {closed[phase]}/{totals[phase]}")
    key = next_open(tasks)
    if key:
        print(f"Primera abierta: {key} · {tasks[key][1]}")
    else:
        print("No quedan casillas abiertas.")


if __name__ == "__main__":
    try:
        main()
    except (OSError, ValueError, subprocess.CalledProcessError) as error:
        raise SystemExit(f"Error: {error}") from error
