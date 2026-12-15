"""Copia coherente de SQLite y restauración en una instalación vacía de SNF."""
import argparse
import hashlib
import os
from contextlib import closing
from datetime import datetime, timezone
from pathlib import Path
import re
import shutil
import sqlite3
import subprocess
import tempfile


DB = Path("/var/lib/snf/game.db")
BACKUPS = Path("/var/backups/snf")


def require(ok, message):
    if not ok:
        raise ValueError(message)


def digest(path):
    with path.open("rb") as stream:
        return hashlib.file_digest(stream, "sha256").hexdigest()


def readonly(path):
    require(path.is_file() and not path.is_symlink() and path.stat().st_size > 0,
            f"Archivo ausente, vacío o enlace: {path}")
    return sqlite3.connect(path.resolve().as_uri() + "?mode=ro", uri=True)


def validate(path):
    with closing(readonly(path)) as db:
        db.execute("PRAGMA trusted_schema=OFF")
        require(db.execute("PRAGMA integrity_check").fetchall() == [("ok",)],
                "La base no supera integrity_check.")
        require(db.execute("PRAGMA foreign_key_check").fetchone() is None,
                "La base contiene referencias huérfanas.")
        require(db.execute("SELECT 1 FROM sqlite_schema WHERE type='table'").fetchone(),
                "La base no contiene tablas.")


def backup(source, folder):
    stamp = datetime.now(timezone.utc).strftime("%Y%m%dT%H%M%S%fZ")
    output = folder / f"snf-{stamp}.db"
    with tempfile.TemporaryDirectory(dir=folder) as temp:
        image = Path(temp) / "snapshot.db"
        with closing(readonly(source)) as live, closing(sqlite3.connect(image)) as copy:
            live.backup(copy, pages=128)
            # La imagen transportable no necesita los ficheros WAL o SHM.
            require(copy.execute("PRAGMA journal_mode=DELETE").fetchone()[0] == "delete",
                    "No se pudo consolidar la imagen.")
        validate(image)
        image.chmod(0o600)
        checksum = digest(image)
        os.link(image, output)
    return output, checksum


def restore(source, expected, target, owner=None):
    require(re.fullmatch(r"[a-fA-F0-9]{64}", expected), "Indica el SHA-256 completo.")
    require(source.is_file() and not source.is_symlink(), "Se requiere un archivo real.")
    for suffix in ("", "-wal", "-shm", "-journal"):
        require(not os.path.lexists(str(target) + suffix),
                "El destino contiene una base o auxiliares. No se sobrescribe.")
    with tempfile.TemporaryDirectory(dir=target.parent) as temp:
        candidate = Path(temp) / "restored.db"
        shutil.copyfile(source, candidate)
        require(digest(candidate) == expected.lower(), "SHA-256 incorrecto.")
        validate(candidate)
        candidate.chmod(0o600)
        if owner is not None:
            shutil.chown(candidate, user=owner, group=owner)
        # El enlace falla de forma atómica si el destino apareció entretanto.
        os.link(candidate, target)


def self_test():
    with tempfile.TemporaryDirectory() as temp:
        folder = Path(temp)
        original = folder / "live.db"
        target = folder / "game.db"
        with closing(sqlite3.connect(original)) as db:
            db.execute("PRAGMA journal_mode=WAL")
            db.execute("PRAGMA wal_autocheckpoint=0")
            db.execute("CREATE TABLE visits(id INTEGER PRIMARY KEY, balance INTEGER)")
            db.execute("INSERT INTO visits VALUES(1, 17)")
            db.commit()
            image, checksum = backup(original, folder)
            db.execute("UPDATE visits SET balance=19")
            db.commit()
        bad = folder / "bad.db"
        bad.write_bytes(b"corrupted")
        for source, expected in ((image, "0" * 64), (bad, digest(bad))):
            try:
                restore(source, expected, target)
            except (ValueError, sqlite3.DatabaseError):
                require(not target.exists(), "Quedó un destino parcial.")
            else:
                raise RuntimeError("Se aceptó una imagen inválida.")
        restore(image, checksum, target)
        with closing(readonly(target)) as db:
            require(db.execute("SELECT * FROM visits").fetchall() == [(1, 17)],
                    "El saldo restaurado no coincide con la instantánea.")
        before = digest(target)
        try:
            restore(image, checksum, target)
        except ValueError:
            require(before == digest(target), "Se cambió el destino.")
        else:
            raise RuntimeError("Se admitió la sobrescritura.")
    print("OK: instantánea WAL, saldo, SHA-256, corrupción y destino ocupado.")


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    modes = parser.add_subparsers(dest="action", required=True)
    modes.add_parser("self-test")
    modes.add_parser("backup")
    load = modes.add_parser("restore")
    load.add_argument("source", type=Path)
    load.add_argument("sha256")
    args = parser.parse_args()
    if args.action == "self-test":
        self_test()
        return
    require(hasattr(os, "geteuid") and os.geteuid() == 0, "Ejecuta sudo bash ops/data.sh.")
    if args.action == "backup":
        path, checksum = backup(DB, BACKUPS)
        print(f"{checksum}  {path}")
    else:
        status = subprocess.check_output(
            ["/usr/bin/systemctl", "show", "snf.service", "-p", "ActiveState", "--value"],
            text=True,
        ).strip()
        require(status == "inactive", "La unidad snf debe estar inactiva.")
        restore(args.source, args.sha256, DB, owner="snf")
        print("Restauración verificada. El servicio sigue detenido.")


if __name__ == "__main__":
    os.umask(0o077)
    try:
        main()
    except (ValueError, OSError, sqlite3.Error, subprocess.SubprocessError) as error:
        raise SystemExit(f"SNF: {error}") from error
