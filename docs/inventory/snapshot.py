"""Copy a stopped, trusted local inventory into a new backup or restore directory."""

import argparse
from contextlib import closing
import hashlib
from pathlib import Path
import shutil
import sqlite3
import stat

FILES = ("cedar.sqlite", "birch.sqlite", "login.v1")
MANIFEST = "SHA256SUMS"


def inspect(folder, backup):
    mode = folder.lstat().st_mode
    if not stat.S_ISDIR(mode) or mode & 0o077:
        raise ValueError("expected a private directory without a symlink")
    names = (*FILES, MANIFEST) if backup else FILES
    if {p.name for p in folder.iterdir()} != set(names):
        raise ValueError("unexpected or missing files, check the directory and stop the dashboard")
    for name in names:
        info = (folder / name).lstat()
        if not stat.S_ISREG(info.st_mode) or info.st_mode & 0o077 or info.st_nlink != 1:
            raise ValueError(f"expected a private regular file without links for {name}")
    if (folder / "login.v1").stat().st_size != 64:
        raise ValueError("invalid login.v1 size")
    login = (folder / "login.v1").read_bytes()
    if login[:32] == login[32:] or bytes(32) in (login[:32], login[32:]):
        raise ValueError("invalid login verifiers")
    lines = []
    for name in FILES:
        digest = hashlib.sha256((folder / name).read_bytes()).hexdigest()
        lines.append(f"{digest}  {name}\n")
    sums = "".join(lines).encode("ascii")
    if backup and (folder / MANIFEST).read_bytes() != sums:
        raise ValueError("backup checksum mismatch")
    return sums


def verify_databases(folder):
    for role in ("Cedar", "Birch"):
        path = folder / (role.lower() + ".sqlite")
        with closing(sqlite3.connect(path.as_uri() + "?mode=ro", uri=True)) as db:
            if db.execute("PRAGMA user_version").fetchone() != (1,):
                raise ValueError(f"{role} has an unsupported database version")
            if db.execute("PRAGMA integrity_check").fetchall() != [("ok",)]:
                raise ValueError(f"{role} failed SQLite integrity check")
            if db.execute("SELECT slot,name FROM local_owner").fetchall() != [(1, role)]:
                raise ValueError(f"{role} account mismatch")
            db.execute("SELECT id,label FROM examples LIMIT 0")
            db.execute("SELECT seq,id,label,action,at FROM activity LIMIT 0")


def copy_inventory(source, destination, *, restore):
    source = Path(source).absolute()
    destination = Path(destination).absolute()
    sums = inspect(source, restore)
    if source.resolve() in destination.resolve().parents:
        raise ValueError("choose a destination outside the source")
    destination.mkdir(mode=0o700)
    try:
        for name in FILES:
            with (source / name).open("rb") as src, (destination / name).open("xb") as dst:
                shutil.copyfileobj(src, dst)
            (destination / name).chmod(0o600)
        if not restore:
            manifest = destination / MANIFEST
            manifest.write_bytes(sums)
            manifest.chmod(0o600)
        if inspect(destination, not restore) != sums or inspect(source, restore) != sums:
            raise ValueError("inventory changed during copy")
        verify_databases(destination)
    except BaseException:
        shutil.rmtree(destination)
        raise


if __name__ == "__main__":
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("action", choices=("backup", "restore"))
    parser.add_argument("source")
    parser.add_argument("destination")
    args = parser.parse_args()
    try:
        copy_inventory(args.source, args.destination, restore=args.action == "restore")
    except (OSError, ValueError, sqlite3.Error) as error:
        parser.error(str(error))
    print(f"Verified {args.action} in {args.destination}")
