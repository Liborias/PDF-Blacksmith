"""Read split output names without modifying the source list or opening Excel."""

import csv
from io import BytesIO, StringIO
from pathlib import Path, PurePosixPath
from posixpath import normpath
from xml.etree import ElementTree as XML
from zipfile import BadZipFile, ZipFile


MAX_INPUT = 8 * 1024 * 1024
MAX_EDIT_UNITS = 1_000_000
SHEET = "{http://schemas.openxmlformats.org/spreadsheetml/2006/main}"
REL = "{http://schemas.openxmlformats.org/officeDocument/2006/relationships}"


class SplitNameImportError(ValueError):
    pass


def read_limited(stream):
    data = stream.read(MAX_INPUT + 1)
    if len(data) > MAX_INPUT:
        raise SplitNameImportError("Soubor se seznamem nebo jeho list je příliš velký.")
    return data


def decode_list(data):
    if data.startswith((b"\xff\xfe", b"\xfe\xff")):
        return data.decode("utf-16")
    try:
        return data.decode("utf-8-sig")
    except UnicodeDecodeError:
        return data.decode("cp1250")


def csv_names(text):
    sample = text[:8192]
    if len(sample) < len(text) and "\n" in sample:
        sample = sample.rsplit("\n", 1)[0]
    try:
        delimiter = csv.Sniffer().sniff(sample, delimiters=",;\t").delimiter
    except csv.Error:
        delimiter = ","
    for row in csv.reader(StringIO(text, newline=""), delimiter=delimiter, strict=True):
        if row and row[0].strip():
            yield row[0].strip()


def xml_entry(book, name):
    with book.open(name) as part:
        data = read_limited(part)
    # SpreadsheetML parts only need UTF-8/UTF-16 text without declarations
    # of entities or external documents.
    clear = data.replace(b"\0", b"").upper()
    if b"<!DOCTYPE" in clear or b"<!ENTITY" in clear:
        raise SplitNameImportError("XML část XLSX obsahuje nepodporované deklarace.")
    return XML.fromstring(data)


def runs(element):
    direct = element.findtext(SHEET+"t", "")
    return direct + "".join(part.findtext(SHEET+"t", "") for part in element.findall(SHEET+"r"))


def xlsx_names(data):
    with ZipFile(BytesIO(data)) as book:
        workbook = xml_entry(book, "xl/workbook.xml")
        sheet = workbook.find(f"{SHEET}sheets/{SHEET}sheet")
        if sheet is None:
            raise SplitNameImportError("Sešit XLSX neobsahuje list.")
        relationships = xml_entry(book, "xl/_rels/workbook.xml.rels")
        relation = next((entry for entry in relationships if entry.get("Id") == sheet.get(REL+"id")), None)
        if relation is None or relation.get("TargetMode") == "External" or not relation.get("Type", "").endswith("/worksheet"):
            raise SplitNameImportError("První list XLSX nelze načíst.")
        target = relation.get("Target", "")
        part = normpath(target.lstrip("/") if target.startswith("/") else "xl/"+target)
        if not part.startswith("xl/") or "\\" in part or ".." in PurePosixPath(part).parts:
            raise SplitNameImportError("První list XLSX má neplatnou cestu.")
        worksheet = xml_entry(book, part)
        shared = None
        for row in worksheet.findall(f"{SHEET}sheetData/{SHEET}row"):
            for cell in row.findall(SHEET+"c"):
                address = cell.get("r", "A1")
                if not (address.startswith("A") and address[1:].isdecimal()):
                    break
                kind = cell.get("t")
                value = cell.findtext(SHEET+"v", "")
                if kind == "inlineStr":
                    inline = cell.find(SHEET+"is")
                    value = runs(inline) if inline is not None else ""
                elif kind == "s" and value:
                    if shared is None:
                        pieces = xml_entry(book, "xl/sharedStrings.xml")
                        shared = [runs(piece) for piece in pieces.findall(SHEET+"si")]
                    index = int(value)
                    if not 0 <= index < len(shared):
                        raise SplitNameImportError("Buňka XLSX odkazuje na neplatný text.")
                    value = shared[index]
                elif kind == "e":
                    raise SplitNameImportError("První sloupec XLSX obsahuje buňku s chybou.")
                if value.strip():
                    yield value.strip()
                break


def import_names(source: Path):
    kind = source.suffix.lower()
    if kind not in {".txt", ".csv", ".xlsx"}:
        raise SplitNameImportError("Vyberte soubor TXT, CSV nebo XLSX.")
    try:
        with source.open("rb") as stream:
            data = read_limited(stream)
        if kind == ".txt":
            text = decode_list(data).replace("\r\n", "\n").replace("\r", "\n")
        else:
            names = list(csv_names(decode_list(data)) if kind == ".csv" else xlsx_names(data))
            if any("\n" in name or "\r" in name for name in names):
                raise SplitNameImportError("Importovaný název obsahuje zalomení řádku.")
            text = "\n".join(names)
        if not text.strip():
            raise SplitNameImportError("Soubor neobsahuje žádné názvy.")
        if "\0" in text or len(text.encode("utf-16-le")) + 2 * text.count("\n") > 2 * MAX_EDIT_UNITS:
            raise SplitNameImportError("Seznam je příliš dlouhý nebo obsahuje neplatný znak.")
    except SplitNameImportError:
        raise
    except (OSError, UnicodeError, csv.Error, BadZipFile, XML.ParseError, KeyError, ValueError, RuntimeError) as exc:
        raise SplitNameImportError("Seznam názvů se nepodařilo načíst. Zkontrolujte formát souboru.") from exc
    return {"split_names_text": text, "split_names_literal": kind != ".txt"}
