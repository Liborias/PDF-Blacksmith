"""Experimental target identity snapshot, no write or publish operation.

Capture before asking for overwrite approval, recheck after approval and
immediately before publication. This is not atomic compare-and-replace.
"""
from dataclasses import dataclass
from hashlib import sha256
import os
from pathlib import Path
import stat


class TargetChanged(Exception):
    """Fixed error codes; no private paths."""


@dataclass(frozen=True)
class TargetSnapshot:
    path: str
    parent_identity: tuple
    file_state: tuple | None
    digest: bytes | None


def identity(s):
    return (s.st_dev, s.st_ino)


def state(s):
    return (*identity(s), s.st_mode, s.st_size, s.st_mtime_ns, s.st_ctime_ns)


def regular(s):
    return (stat.S_ISREG(s.st_mode) and not
            (getattr(s, "st_file_attributes", 0) &
             getattr(stat, "FILE_ATTRIBUTE_REPARSE_POINT", 0)))


def capture_target(destination):
    path = Path(os.path.abspath(destination))
    try:
        parent = path.parent.stat()
        if not stat.S_ISDIR(parent.st_mode) or not parent.st_ino:
            raise TargetChanged("unsupported_parent")
        try:
            before = path.lstat()
        except FileNotFoundError:
            return TargetSnapshot(str(path), identity(parent), None, None)
        if not regular(before) or not before.st_ino:
            raise TargetChanged("unsupported_target")
        digest = sha256()
        with path.open("rb") as f:
            opened = os.fstat(f.fileno())
            # Windows pathname stat may report cached directory-entry metadata
            # after rename/hardlink. Use fresh handle metadata for comparison.
            if not regular(opened) or not opened.st_ino:
                raise TargetChanged("unsupported_target")
            for block in iter(lambda: f.read(1024 * 1024), b""):
                digest.update(block)
            if state(os.fstat(f.fileno())) != state(opened):
                raise TargetChanged("target_changed")
            if not regular(path.lstat()):
                raise TargetChanged("target_changed")
            with path.open("rb") as recheck:
                if state(os.fstat(recheck.fileno())) != state(opened):
                    raise TargetChanged("target_changed")
            if not regular(path.lstat()) or identity(path.parent.stat()) != identity(parent):
                raise TargetChanged("target_changed")
        return TargetSnapshot(str(path), identity(parent), state(opened), digest.digest())
    except OSError as exc:
        raise TargetChanged("target_unavailable") from exc


def verify_target(destination, approved, *, protected=()):
    if not isinstance(approved, TargetSnapshot):
        raise TargetChanged("missing_target_snapshot")
    current = capture_target(destination)
    if current != approved:
        raise TargetChanged("target_changed")
    try:
        target = Path(current.path)
        for source in protected:
            source = Path(source)
            if target.resolve() == source.resolve():
                raise TargetChanged("protected_destination")
            if current.file_state is not None:
                with source.open("rb") as protected_file:
                    if identity(os.fstat(protected_file.fileno())) == current.file_state[:2]:
                        raise TargetChanged("protected_destination")
    except OSError as exc:
        raise TargetChanged("target_unavailable") from exc
    return current
