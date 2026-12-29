"""Document-only font sources for editing. Never install fonts or store permissions."""
from hashlib import sha256
from io import BytesIO

from fontTools.ttLib import TTFont
import pikepdf as pdf

from save_font_inventory import metadata, restrictions


KEY = "/PBFontFamilies"
PREFIX = "PBFace-"


def replace_catalog(document, programs):
    # Keep one reference per physical face, including those used on several pages.
    old = document.Root.get(KEY)
    if old is not None:
        if not isinstance(old, pdf.Dictionary) or old.get("/Version") != 1:
            raise ValueError("Unknown font catalog format")
        del document.Root[KEY]
    if programs:
        faces = [pdf.Dictionary(PostScript=ps, Digest=digest, FontFile2=stream)
                 for ps, (stream, digest) in sorted(programs.items())]
        document.Root[KEY] = document.make_indirect(pdf.Dictionary(Version=1, Faces=faces))


def read_faces(document, selected=None):
    catalog = document.Root.get(KEY)
    if catalog is None:
        return
    if not isinstance(catalog, pdf.Dictionary) or catalog.get("/Version") != 1:
        raise ValueError("Invalid font catalog")
    records = catalog.get("/Faces")
    if not isinstance(records, pdf.Array) or len(records) > 4096:
        raise ValueError("Invalid font list")
    seen = set()
    for entry in records:
        name, digest = str(entry.PostScript), str(entry.Digest)
        alias = PREFIX + digest[:40]
        if selected is not None and alias != selected:
            continue
        if name in seen or not isinstance(entry.FontFile2, pdf.Stream):
            raise ValueError("Duplicate or invalid font")
        seen.add(name)
        data = entry.FontFile2.read_bytes()
        if not 0 < len(data) <= 64 << 20 or sha256(data).hexdigest() != digest:
            raise ValueError("Changed font")
        with TTFont(BytesIO(data), lazy=True) as tt:
            info = metadata(tt)
            if (not info["truetype"] or info["postscript"] != name or "fvar" in tt
                    or not tt.getBestCmap()):
                raise ValueError("Invalid font identity")
            reasons = restrictions(info["version"], info["flags"], subset=False, editable=True)
            yield dict(alias=alias, name=name, family=info["family"], face=info["face"],
                       digest=digest, reasons=reasons), data


def editing_program(document, family):
    """Only explicit document aliases may resolve a face from the PDF."""
    if not isinstance(family, str) or not family.startswith(PREFIX):
        return None
    from text_edit import TextError
    try:
        matches = list(read_faces(document, family))
    except Exception as exc:
        raise TextError("Vložený řez se nepodařilo ověřit.") from exc
    if len(matches) != 1:
        raise TextError("Vybraný řez již není v dokumentu dostupný.")
    info, data = matches[0]
    if info["reasons"]:
        raise TextError("Oprávnění z uložení nelze použít pro další vložení tohoto řezu.")
    return data


def picker_faces(document, previews=False):
    """Supply private screen fonts only for unrestricted catalog entries."""
    from base64 import b64encode
    from fontTools.fontBuilder import FontBuilder
    remaining = 32 << 20
    results = []
    for info, data in read_faces(document):
        results.append(info)
        if not previews or info["reasons"] or len(data) > remaining:
            continue
        try:
            # Do not let an installed face with the same name win GDI matching.
            key = info["alias"][:31]
            with TTFont(BytesIO(data), recalcTimestamp=False) as tt:
                if "DSIG" in tt:
                    del tt["DSIG"]
                FontBuilder(font=tt).setupNameTable(dict(familyName=key, styleName="Regular",
                    uniqueFontIdentifier=key, fullName=key, psName=key, version="Version 1.0"))
                buf = BytesIO()
                tt.save(buf)
            if buf.tell() <= remaining:
                remaining -= buf.tell()
                info["preview"] = b64encode(buf.getvalue()).decode("ascii")
        except Exception:
            # An unusable preview must never trigger a system-font substitution.
            continue
    return results
