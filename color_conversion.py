"""Object-preserving colour conversion primitives for PDF Blacksmith.

No raster fallback is performed here. Unsupported PDF constructs fail explicitly
instead of silently producing a false 'CMYK K only' claim.
"""
import datetime
import math
import struct
from decimal import Decimal
from functools import lru_cache, partial
from itertools import product
from pathlib import Path
from zlib import compress

import pikepdf


class ColorConversionError(ValueError):
    pass


def _fixed(value):
    return struct.pack(">i", round(value * 65536))


def gray_gamma_icc(gamma):
    """Generate a genuine ICC v2 one-channel Gray Gamma profile (D50 PCS)."""
    if gamma not in (1.8, 2.2):
        raise ColorConversionError("Nepodporovaná gamma šedého profilu.")
    d50 = b"".join(_fixed(v) for v in (0.9642, 1, 0.8249))
    name = ("PDF Blacksmith Gray Gamma " + str(gamma)).encode("ascii")
    entries = [
        (b"wtpt", b"XYZ " + b"\0"*4 + d50),
        (b"kTRC", b"curv" + b"\0"*4 + struct.pack(">IH", 1, round(gamma*256))),
        (b"desc", b"desc" + b"\0"*4 + struct.pack(">I", len(name)+1) + name + b"\0" + bytes(8)),
    ]
    header = bytearray(128)
    header[4:8] = b"PBsm"
    header[8:12] = b"\x02\x10\0\0"
    header[12:16], header[16:20], header[20:24] = b"mntr", b"GRAY", b"XYZ "
    now = datetime.datetime.now(datetime.timezone.utc)
    header[24:36] = struct.pack(">6H", now.year, now.month, now.day, now.hour, now.minute, now.second)
    header[36:40], header[40:44] = b"acsp", b"MSFT"
    header[64:68], header[68:80], header[80:84] = struct.pack(">I", 1), d50, b"PBsm"
    table, binary = struct.pack(">I", len(entries)), b""
    offset = 128 + 4 + 12*len(entries)
    for signature, body in entries:
        table += signature + struct.pack(">II", offset+len(binary), len(body))
        binary += body + b"\0"*((-len(body)) % 4)
    result = bytes(header) + table + binary
    return struct.pack(">I", len(result)) + result[4:]


def resolve_gray_icc(key, custom=""):
    """Return (bytes|None, label). 'automatic' uses Ghostscript defaults."""
    if key in ("", "automatic"):
        return None, "Automaticky"
    if key in ("gamma18", "gamma22"):
        gamma = 1.8 if key == "gamma18" else 2.2
        return gray_gamma_icc(gamma), "Gray Gamma " + str(gamma)
    if key == "custom":
        path = Path(custom)
        if not path.is_file() or path.stat().st_size > 32_000_000:
            raise ColorConversionError("Vyberte platný šedý profil ICC (.icc/.icm).")
        data = path.read_bytes()
        if not (128 <= len(data) <= 32_000_000 and int.from_bytes(data[:4], "big") == len(data)
                and data[16:20] == b"GRAY" and data[36:40] == b"acsp"):
            raise ColorConversionError("Zvolený ICC profil není jednosložkový Gray.")
        return data, path.stem
    raise ColorConversionError("Neznámý šedý ICC profil.")


def _colored_tile(obj):
    return isinstance(obj, pikepdf.Stream) and obj.get("/PatternType") == 1 and obj.get("/PaintType") == 1


def _soft_mask_roots(obj):
    resources = obj.get("/Resources", {})
    states = list(resources.get("/ExtGState", {}).values())
    for pattern in resources.get("/Pattern", {}).values():
        if isinstance(pattern, pikepdf.Dictionary) and pattern.get("/PatternType") == 2:
            states.append(pattern.get("/ExtGState"))
    for state in states:
        if not isinstance(state, pikepdf.Dictionary):
            continue
        mask = state.get("/SMask")
        if isinstance(mask, pikepdf.Dictionary) and isinstance(group := mask.get("/G"), pikepdf.Stream):
            yield group


def _walk_content_roots(roots, *, colored_tiles=False, soft_masks=False):
    seen = set()

    def walk(obj):
        reference = obj.objgen if obj.is_indirect else id(obj)
        if reference in seen:
            return
        seen.add(reference)
        yield obj
        resources = obj.get("/Resources", {})
        xobjects = resources.get("/XObject", {})
        for sub in xobjects.values():
            if sub.get("/Subtype") == pikepdf.Name.Form:
                yield from walk(sub)
        if colored_tiles:
            for pat in resources.get("/Pattern", {}).values():
                if _colored_tile(pat):
                    yield from walk(pat)
        if soft_masks:
            for group in _soft_mask_roots(obj):
                yield from walk(group)

    for obj in roots:
        yield from walk(obj)


def _walk_streams(pdf, *, colored_tiles=False):
    """Yield page and Form XObject content streams, each only once."""
    return _walk_content_roots((page.obj for page in pdf.pages), colored_tiles=colored_tiles)


def _k_blending_group(obj):
    group = obj.get("/Group")
    if (not isinstance(group, pikepdf.Dictionary) or group.get("/S") != pikepdf.Name.Transparency
            or group.get("/CS") not in (pikepdf.Name.DeviceGray, pikepdf.Name.DeviceRGB)):
        return None
    # A Gray/RGB blending group can feed neutral output through the CMYK
    # ICC transform and generate CMY instead of K. Keep the existing flags.
    replacement = pikepdf.Dictionary(dict(group.items()))
    replacement.CS = pikepdf.Name.DeviceCMYK
    return replacement


def use_k_page_blending(pdf, page_numbers):
    changed = []
    for number in page_numbers:
        page = pdf.pages[number - 1].obj
        if (group := _k_blending_group(page)) is not None:
            page.Group = group
            changed.append(number)
    return changed


def use_k_form_blending(pdf, page_numbers):
    """Repair the Forms painted on affected pages, copying only changed branches."""
    forms = {}

    def repair_resources(obj):
        resources = obj.get("/Resources")
        if not isinstance(resources, pikepdf.Dictionary):
            return None
        xobjects = resources.get("/XObject")
        if not isinstance(xobjects, pikepdf.Dictionary) or not any(
            isinstance(item, pikepdf.Stream) and item.get("/Subtype") == pikepdf.Name.Form
            for item in xobjects.values()
        ):
            return None
        replacements = {}
        names = {str(args[0]) for args, _ in pikepdf.parse_content_stream(obj, "Do") if len(args) == 1}
        for name in sorted(names):
            form = xobjects.get(name)
            if isinstance(form, pikepdf.Stream) and form.get("/Subtype") == pikepdf.Name.Form:
                if (replacement := repair_form(form)) is not None:
                    replacements[name] = replacement
        if not replacements:
            return None
        updated = pikepdf.Dictionary(dict(resources.items()))
        updated.XObject = pikepdf.Dictionary(dict(xobjects.items()) | replacements)
        return updated

    def repair_form(form):
        if form.objgen in forms:
            return forms[form.objgen]
        forms[form.objgen] = None  # Break cyclic Form references.
        resources = repair_resources(form)
        group = _k_blending_group(form)
        if group is None and resources is None:
            return None
        # Keep the original stream and resource dictionaries for every other
        # use, including a reference from an ExtGState soft mask (/SMask /G).
        entries = {key: value for key, value in form.items() if key != "/Length"}
        if resources is not None:
            entries["/Resources"] = resources
        if group is not None:
            entries["/Group"] = group
        replacement = pdf.make_stream(form.read_raw_bytes(), pikepdf.Dictionary(entries))
        forms[form.objgen] = replacement
        return replacement

    changed = []
    for number in page_numbers:
        page = pdf.pages[number - 1].obj
        if (resources := repair_resources(page)) is not None:
            page.Resources = resources
            changed.append(number)
    return changed


def _replace_instructions(pdf, obj, conversion):
    instructions = pikepdf.parse_content_stream(obj)
    updated, replacements = [], 0
    for args, op in instructions:
        new = conversion(args, str(op))
        if new is not None:
            updated.append(new)
            replacements += 1
        else:
            updated.append((args, op))
    if replacements:
        data = pikepdf.unparse_content_stream(updated)
        if obj.get("/Type") == pikepdf.Name.Page:
            obj.Contents = pdf.make_stream(data)
        else:
            obj.write(data)
    return replacements


def convert_rich_black(pdf, threshold=0.999):
    """Remove CMY from DeviceCMYK rich black vector/text paints only.

    Photos, spot colours, ICCBased values and otherwise-coloured objects are
    deliberately left unchanged (rather than being misclassified as black).
    """
    def replacement(args, operator):
        if operator not in ("k", "K") or len(args) != 4:
            return None
        c, m, y, black = map(float, args)
        if black >= threshold and max(c, m, y) > 0:
            return ([0, 0, 0, 1], pikepdf.Operator(operator))
        return None
    return sum(_replace_instructions(pdf, obj, replacement) for obj in _walk_streams(pdf))


def preserve_solid_black_for_gray(pdf):
    """Keep source CMYK K=100% text and vector artwork completely black."""
    def replacement(args, operator):
        if operator not in ("k", "K") or len(args) != 4:
            return None
        if float(args[3]) >= 0.999:
            return ([0], pikepdf.Operator("g" if operator == "k" else "G"))
        return None
    return sum(_replace_instructions(pdf, obj, replacement) for obj in _walk_streams(pdf))


def _shading_error(reason):
    return ColorConversionError(f"Vektorový přechod nelze převést do explicitního CMYK pouze s K. {reason} Zvolte DeviceGray.")


def _shading_values(values, length):
    if (not isinstance(values, (pikepdf.Array, tuple)) or len(values) != length
            or any(type(value) not in (int, float, Decimal) or not math.isfinite(value) for value in values)):
        raise _shading_error("Přechod má neplatnou šedou funkci nebo barvu pozadí.")
    return tuple(values)


def _gray_function_to_k(pdf, function, converted):
    if not isinstance(function, (pikepdf.Stream, pikepdf.Dictionary)):
        raise _shading_error("Chybí funkce přechodu.")
    key = function.objgen if function.is_indirect else None
    if key is not None:
        if key in converted:
            if converted[key] is None:
                raise _shading_error("Funkce přechodu odkazuje sama na sebe.")
            return converted[key]
        converted[key] = None

    entries = {name: value for name, value in function.items() if name != "/Length"}
    _shading_values(function.get("/Domain"), 2)
    function_type = function.get("/FunctionType")
    if "/Range" in function:
        lo, hi = _shading_values(function.Range, 2)
        entries["/Range"] = pikepdf.Array([1 - hi, 1 - lo])
    if function_type == 0 and isinstance(function, pikepdf.Stream):
        # Reverse the sample-to-output mapping, keeping the compressed sample stream.
        first, last = _shading_values(function.get("/Decode", function.get("/Range")), 2)
        _shading_values(function.get("/Range"), 2)
        entries["/Decode"] = pikepdf.Array([1 - first, 1 - last])
        result = pdf.make_stream(function.read_raw_bytes(), pikepdf.Dictionary(entries))
    elif function_type == 2 and isinstance(function, pikepdf.Dictionary):
        first, = _shading_values(function.get("/C0", (0,)), 1)
        last, = _shading_values(function.get("/C1", (1,)), 1)
        entries["/C0"], entries["/C1"] = pikepdf.Array([1 - first]), pikepdf.Array([1 - last])
        result = pikepdf.Dictionary(entries)
    elif function_type == 3 and isinstance(function, pikepdf.Dictionary):
        children = function.get("/Functions")
        if not isinstance(children, pikepdf.Array) or not len(children):
            raise _shading_error("Chybí dílčí funkce přechodu.")
        entries["/Functions"] = pikepdf.Array(_gray_function_to_k(pdf, child, converted) for child in children)
        result = pikepdf.Dictionary(entries)
    else:
        raise _shading_error("Typ funkce přechodu zatím není podporovaný.")
    if key is not None:
        converted[key] = result
    return result


def _gray_shading_to_k(pdf, shading):
    if (not isinstance(shading, pikepdf.Dictionary) or shading.get("/ShadingType") not in (2, 3)
            or shading.get("/ColorSpace") != pikepdf.Name.DeviceGray):
        raise _shading_error("Podporované jsou šedé lineární a radiální přechody.")
    function = shading.get("/Function")
    if isinstance(function, pikepdf.Array):
        if len(function) != 1:
            raise _shading_error("Šedý přechod má více než jednu výstupní složku.")
        function = function[0]
    black = _gray_function_to_k(pdf, function, {})
    zero = pdf.make_indirect(pikepdf.Dictionary(FunctionType=2, Domain=black.Domain, N=1,
                                               C0=pikepdf.Array([0]), C1=pikepdf.Array([0])))
    result = pikepdf.Dictionary(dict(shading.items()))
    result.ColorSpace = pikepdf.Name.DeviceCMYK
    # PDF allows a separate one-output function for each color component.
    result.Function = pikepdf.Array([zero, zero, zero, black])
    if "/Background" in shading:
        gray, = _shading_values(shading.Background, 1)
        result.Background = pikepdf.Array([0, 0, 0, 1 - gray])
    return pdf.make_indirect(result)


def _mask_content_refs(pdf):
    roots = (group for obj in _walk_streams(pdf, colored_tiles=True) for group in _soft_mask_roots(obj))
    return {obj.objgen for obj in _walk_content_roots(roots, colored_tiles=True, soft_masks=True)}


def _k_color_key_mask(pdf, image, key, bits):
    if bits not in (1, 2, 4, 8) or len(key) != 2 or any(type(value) is not int for value in key):
        raise ColorConversionError("Obrázek obsahuje neplatný barevný klíč průhlednosti. Zvolte DeviceGray.")
    last_sample = (1 << bits) - 1
    lo, hi = key
    if not 0 <= lo <= hi <= last_sample:
        raise ColorConversionError("Barevný klíč průhlednosti je mimo rozsah vzorků obrázku. Zvolte DeviceGray.")
    # Keep a sample-based key when the conversion is an exact reversal or
    # expansion. A separate stencil can interpolate differently at the edges.
    scale = 255 // last_sample
    decoded = tuple(image.get("/Decode") or (0, 1))
    pdf_image = pikepdf.PdfImage(image)
    if decoded == (0, 1):
        return pikepdf.Array([0, 0, 0, 0, 0, 0, 255 - hi * scale, 255 - lo * scale])
    if decoded == (1, 0) and not any(f in ("/DCTDecode", "/JPXDecode") for f in pdf_image.filters):
        return pikepdf.Array([0, 0, 0, 0, 0, 0, lo * scale, hi * scale])

    # Decode can map masked and unmasked samples to the same tone. Build
    # the stencil directly from their original, undecoded sample values.
    transparent = [255 if lo * scale <= level <= hi * scale else 0 for level in range(256)]
    with pdf_image.as_pil_image(apply_decode_array=False, apply_mask=False) as raw:
        with raw.convert("L") as gray, gray.point(transparent, mode="1") as mask:
            return pdf.make_stream(compress(mask.tobytes()), Filter=pikepdf.Name.FlateDecode,
                                   Type=pikepdf.Name.XObject, Subtype=pikepdf.Name.Image,
                                   Width=mask.width, Height=mask.height, ImageMask=True, BitsPerComponent=1,
                                   Interpolate=bool(image.get("/Interpolate", False)))


def gray_to_explicit_k(pdf):
    """Convert gray paint, axial/radial shadings and grayscale images to DeviceCMYK.

    Abort for unsupported painting operators or shadings. This prevents
    advertising an explicit-CMYK output when some painted elements remain DeviceGray.
    """
    def replacement(args, operator):
        if operator in ("g", "G") and len(args) == 1:
            gray = min(1, max(0, float(args[0])))
            return ([0, 0, 0, round(1-gray, 8)], pikepdf.Operator("k" if operator == "g" else "K"))
        return None

    vector_count = image_count = 0
    images = {}
    converted_shadings = {}
    mask_refs = None

    def k_shading(obj, shade):
        nonlocal mask_refs
        if obj.get("/Type") != pikepdf.Name.Page:
            if mask_refs is None:
                mask_refs = _mask_content_refs(pdf)
            if obj.objgen in mask_refs:
                raise _shading_error("Stejná kresba se používá také v masce průhlednosti.")
        key = shade.objgen if isinstance(shade, pikepdf.Dictionary) and shade.is_indirect else None
        converted = converted_shadings.get(key)
        if converted is None:
            converted = _gray_shading_to_k(pdf, shade)
            if key is not None:
                converted_shadings[key] = converted
        return converted

    for obj in _walk_streams(pdf, colored_tiles=True):
        vector_count += _replace_instructions(pdf, obj, replacement)
        resources = obj.get("/Resources", {})
        xobjects = resources.get("/XObject", {})
        patterns = resources.get("/Pattern", {})
        color_spaces = resources.get("/ColorSpace", {})
        shadings = resources.get("/Shading", {})
        shading_updates, pattern_updates = {}, {}
        for args, op in pikepdf.parse_content_stream(obj):
            operator = str(op)
            if operator in ("scn", "SCN") and len(args) == 1:
                name = str(args[0])
                pattern = patterns.get(name)
                if _colored_tile(pattern):
                    continue
                if isinstance(pattern, pikepdf.Dictionary) and pattern.get("/PatternType") == 2:
                    if name not in pattern_updates:
                        updated = pikepdf.Dictionary(dict(pattern.items()))
                        updated.Shading = k_shading(obj, pattern.get("/Shading"))
                        pattern_updates[name] = pdf.make_indirect(updated)
                    vector_count += 1
                    continue
            if operator == "sh":
                if len(args) != 1:
                    raise _shading_error("Chybí odkaz na zdroj přechodu.")
                name = str(args[0])
                if name not in shading_updates:
                    shading_updates[name] = k_shading(obj, shadings.get(name))
                vector_count += 1
                continue
            if operator in ("g", "G", "rg", "RG", "sc", "SC", "scn", "SCN"):
                raise ColorConversionError("PDF obsahuje barvu, kterou nelze bezpečně převést do explicitního CMYK. Zvolte DeviceGray, nebo upravte problematický objekt.")
            if operator in ("k", "K") and (len(args) != 4 or any(abs(float(v)) > 0.000001 for v in args[:3])):
                raise ColorConversionError("V převedeném PDF zůstala nenulová složka CMY.")
            if operator in ("cs", "CS") and len(args) == 1:
                space = color_spaces.get(str(args[0]), args[0])
                if isinstance(space, pikepdf.Array) and len(space) == 1 and space[0] == pikepdf.Name.Pattern:
                    space = pikepdf.Name.Pattern
                if space not in (pikepdf.Name.DeviceCMYK, pikepdf.Name.Pattern):
                    raise ColorConversionError("V PDF zůstal výběr jiného barevného prostoru než CMYK.")

            if operator == "INLINE IMAGE":
                raise ColorConversionError("V PDF zůstal vložený obrázek, který nelze bezpečně převést do explicitního CMYK.")
            if operator == "Do" and len(args) == 1:
                image = xobjects.get(str(args[0]))
                if image is not None and image.get("/Subtype") == pikepdf.Name.Image:
                    images[image.objgen] = image
        if shading_updates or pattern_updates:
            # Keep shared sources and their original functions for masks and other uses.
            updated = pikepdf.Dictionary(dict(resources.items()))
            for key, originals, replacements in (("/Shading", shadings, shading_updates),
                                                  ("/Pattern", patterns, pattern_updates)):
                if replacements:
                    updated[key] = pikepdf.Dictionary(dict(originals.items()) | replacements)
            obj.Resources = updated

    masks = {mask.objgen for img in images.values() if isinstance(mask := img.get("/SMask"), pikepdf.Stream)}
    inverted = bytes(range(255, -1, -1))
    for ident, img in images.items():
        if img.get("/ImageMask", False):
            continue
        if img.get("/ColorSpace") != pikepdf.Name.DeviceGray:
            raise ColorConversionError("Výstup obsahuje obrázek mimo prostor DeviceGray; přímý převod do K nebyl proveden.")
        soft_mask = img.get("/SMask")
        bits = int(img.get("/BitsPerComponent", 8))
        if (bits > 8 or ident in masks or (isinstance(soft_mask, pikepdf.Stream) and "/Matte" in soft_mask)):
            raise ColorConversionError("Obrázek používá nepodporovanou masku nebo více než 8 bitů na vzorek. Zvolte DeviceGray.")
        mask = img.get("/Mask")
        if isinstance(mask, pikepdf.Array):
            img.Mask = _k_color_key_mask(pdf, img, mask, bits)
        elif mask is not None and not (isinstance(mask, pikepdf.Stream)
                and mask.get("/Subtype") == pikepdf.Name.Image and mask.get("/ImageMask") is True
                and mask.get("/BitsPerComponent", 1) == 1):
            raise ColorConversionError("Obrázek používá nepodporovaný typ masky průhlednosti. Zvolte DeviceGray.")
        # Keep the samples and polarity of a separate mask. The base image
        # supplies only the opaque tones and is compressed independently.
        with pikepdf.PdfImage(img).as_pil_image(apply_mask=False) as base, base.convert("L") as gray:
            values = gray.tobytes()
        cmyk = bytearray(len(values) * 4)
        cmyk[3::4] = values.translate(inverted)
        img.write(compress(cmyk), filter=pikepdf.Name.FlateDecode)
        img.ColorSpace = pikepdf.Name.DeviceCMYK
        img.BitsPerComponent = 8
        if "/Decode" in img:
            del img["/Decode"]
        image_count += 1
    # PDF's implicit initial paint is DeviceGray black. Set both defaults
    # explicitly on each page so black text without a paint operator is CMYK.
    # Form XObjects intentionally inherit the (now explicit) caller state.
    for page in pdf.pages:
        page.contents_add(b"0 0 0 1 k 0 0 0 1 K\n", prepend=True)
    return vector_count, image_count


def _sampled_gray_tint(function, components):
    """Read the linear one-output tint table that pdfwrite emits for DeviceN."""
    if (not isinstance(function, pikepdf.Stream) or function.get("/FunctionType") != 0
            or function.get("/Order", 1) != 1):
        return None
    try:
        sizes = tuple(function["/Size"])
        bits = function["/BitsPerSample"]
        domain = tuple(map(float, function["/Domain"]))
        gray_range = tuple(map(float, function["/Range"]))
        encode = tuple(map(float, function.get("/Encode", [v for size in sizes for v in (0, size - 1)])))
        decode = tuple(map(float, function.get("/Decode", gray_range)))
    except (KeyError, TypeError, ValueError, OverflowError):
        return None
    if (len(sizes) != components or any(type(size) is not int or size < 1 for size in sizes)
            or type(bits) is not int or bits not in (1, 2, 4, 8, 12, 16, 24, 32)
            or len(domain) != len(encode) or len(domain) != components * 2
            or len(gray_range) != 2 or len(decode) != 2
            or not all(map(math.isfinite, (*domain, *gray_range, *encode, *decode)))
            or any(low >= high for low, high in zip(domain[::2], domain[1::2]))
            or gray_range[0] > gray_range[1]):
        return None
    try:
        samples = function.read_bytes()
    except pikepdf.PdfError:
        return None
    if len(samples) != (math.prod(sizes) * bits + 7) // 8:
        return None
    maximum_sample = (1 << bits) - 1

    def interpolate(values):
        axes, stride = [], 1
        # In a sampled PDF function the first input varies fastest.
        for i, (value, size) in enumerate(zip(values, sizes, strict=True)):
            low, high = domain[2*i:2*i + 2]
            start, end = encode[2*i:2*i + 2]
            fraction = (min(high, max(low, float(value))) - low) / (high - low)
            coordinate = min(size - 1, max(0, start + fraction * (end - start)))
            index = int(coordinate)
            weight = coordinate - index
            neighbors = [(index * stride, 1 - weight)]
            if weight:
                neighbors.append(((index + 1) * stride, weight))
            axes.append(neighbors)
            stride *= size

        sample = 0.0
        for corner in product(*axes):
            first = sum(offset for offset, _ in corner) * bits
            last = first + bits
            packed = int.from_bytes(samples[first // 8:(last + 7) // 8], "big")
            value = (packed >> (-last % 8)) & maximum_sample
            sample += value * math.prod(weight for _, weight in corner)

        gray = decode[0] + sample / maximum_sample * (decode[1] - decode[0])
        gray = min(gray_range[1], max(gray_range[0], gray))
        return [round(min(1, max(0, gray)), 8)]

    return interpolate


def _device_n_gray_table(space):
    if not isinstance(space, pikepdf.Array) or len(space) not in (4, 5):
        return None
    kind, inks, alternate, function = space[:4]
    if (kind != pikepdf.Name.DeviceN or alternate != pikepdf.Name.DeviceGray
            or not isinstance(inks, pikepdf.Array) or not len(inks)
            or not all(isinstance(ink, pikepdf.Name) and str(ink) not in ("/None", "/All") for ink in inks)):
        return None
    table = _sampled_gray_tint(function, len(inks))
    return (len(inks), table) if table is not None else None


def _device_n_image_to_gray(pdf, image, components, tint):
    """Convert the original samples without compositing an opacity mask."""
    from PIL import Image

    width, height, bits = (image.get(key) for key in ("/Width", "/Height", "/BitsPerComponent"))
    soft_mask = image.get("/SMask")
    if (type(width) is not int or type(height) is not int or min(width, height) < 1
            or type(bits) is not int or bits not in (1, 2, 4, 8)
            or image.get("/SMaskInData", 0)
            or isinstance(soft_mask, pikepdf.Stream) and "/Matte" in soft_mask):
        return False
    row_samples = width * components
    row_bytes = (row_samples * bits + 7) // 8
    pixel_limit = Image.MAX_IMAGE_PIXELS
    if pixel_limit is not None and (width * height > pixel_limit or row_bytes * height > 4 * pixel_limit):
        return False

    maximum_sample = (1 << bits) - 1
    color_key = image.get("/Mask")
    key_ranges = ()
    if isinstance(color_key, pikepdf.Array):
        if len(color_key) != 2 * components or any(type(value) is not int for value in color_key):
            return False
        key_ranges = tuple(zip(color_key[::2], color_key[1::2], strict=True))
        if any(not 0 <= low <= high <= maximum_sample for low, high in key_ranges):
            return False
    try:
        decoded = tuple(map(float, image.get("/Decode") or (0, 1) * components))
        samples = image.read_bytes(decode_level=pikepdf.StreamDecodeLevel.all)
    except (TypeError, ValueError, OverflowError, pikepdf.PdfError):
        return False
    if (len(decoded) != 2 * components or not all(map(math.isfinite, decoded))
            or len(samples) != row_bytes * height):
        return False

    levels = tuple((start, (end - start) / maximum_sample)
                   for start, end in zip(decoded[::2], decoded[1::2], strict=True))

    @lru_cache(maxsize=16384)
    def gray_value(pixel):
        inputs = [start + scale * sample for (start, scale), sample in zip(levels, pixel, strict=True)]
        return round(tint(inputs)[0] * 255)

    unpack = None
    if bits < 8:
        unpack = tuple(bytes((byte >> shift) & maximum_sample for shift in range(8 - bits, -1, -bits))
                       for byte in range(256))
    gray = bytearray(width * height)
    mask_stride = (width + 7) // 8
    stencil = bytearray(mask_stride * height) if key_ranges else None
    for y in range(height):
        row = samples[y * row_bytes:(y + 1) * row_bytes]
        if unpack is not None:
            row = b"".join(unpack[byte] for byte in row)[:row_samples]
        for x in range(width):
            pixel = row[x * components:(x + 1) * components]
            gray[y * width + x] = gray_value(pixel)
            if stencil is not None and all(low <= value <= high for (low, high), value in
                                           zip(key_ranges, pixel, strict=True)):
                stencil[y * mask_stride + x // 8] |= 128 >> (x % 8)

    if stencil is not None:
        # A multi-channel color key cannot be carried over by matching Gray samples.
        image.Mask = pdf.make_stream(compress(stencil), Filter=pikepdf.Name.FlateDecode,
                                     Type=pikepdf.Name.XObject, Subtype=pikepdf.Name.Image,
                                     Width=width, Height=height, ImageMask=True, BitsPerComponent=1,
                                     Interpolate=bool(image.get("/Interpolate", False)))
    image.write(compress(gray), filter=pikepdf.Name.FlateDecode)
    image.ColorSpace = pikepdf.Name.DeviceGray
    image.BitsPerComponent = 8
    if "/Decode" in image:
        del image["/Decode"]
    return True


def convert_device_n_images(pdf):
    """Resolve Gray-alternate DeviceN images still painted after pdfwrite."""
    images, protected = {}, set()
    for obj in _walk_streams(pdf, colored_tiles=True):
        candidates = {}
        for name, image in obj.get("/Resources", {}).get("/XObject", {}).items():
            if not isinstance(image, pikepdf.Stream) or image.get("/Subtype") != pikepdf.Name.Image:
                continue
            for key in ("/Mask", "/SMask"):
                if isinstance(mask := image.get(key), pikepdf.Stream):
                    protected.add(mask.objgen)
            space = image.get("/ColorSpace")
            if (not image.get("/ImageMask", False) and isinstance(space, pikepdf.Array)
                    and len(space) and space[0] == pikepdf.Name.DeviceN):
                candidates[name] = image
        if candidates:
            for args, op in pikepdf.parse_content_stream(obj):
                if str(op) == "Do" and len(args) == 1:
                    image = candidates.get(str(args[0]))
                    if image is not None:
                        images[image.objgen] = image

    if not images:
        return False
    # Keep a shared image's data when a transparency mask uses the same object.
    mask_roots = (group for obj in _walk_streams(pdf, colored_tiles=True) for group in _soft_mask_roots(obj))
    for obj in _walk_content_roots(mask_roots, colored_tiles=True, soft_masks=True):
        protected.update(image.objgen for image in obj.get("/Resources", {}).get("/XObject", {}).values()
                         if isinstance(image, pikepdf.Stream) and image.get("/Subtype") == pikepdf.Name.Image)
    changed = False
    for ident, image in images.items():
        if ident in protected:
            continue
        if table := _device_n_gray_table(image.ColorSpace):
            changed = _device_n_image_to_gray(pdf, image, *table) or changed
    return changed


def convert_spot_vectors(pdf, space="Gray"):
    """Resolve vector tints when pdfwrite retains named inks with a process alternate."""
    channels, paints = {"Gray": (1, ("g", "G")), "RGB": (3, ("rg", "RG")), "CMYK": (4, ("k", "K"))}[space]
    device = pikepdf.Name("/Device" + space)
    visited = set()

    def process_tint(spot, tints):
        value, = tints
        domain = spot.get("/Domain", [0, 1])
        tint = min(float(domain[1]), max(float(domain[0]), float(value)))
        weight = tint ** float(spot["/N"])
        domain = spot.get("/Range", [0, 1] * channels)
        result = []
        for index, (first, last) in enumerate(zip(spot["/C0"], spot["/C1"])):
            a, b = float(first), float(last)
            low, high = max(0, float(domain[2*index])), min(1, float(domain[2*index+1]))
            result.append(round(min(high, max(low, a + weight * (b-a))), 8))
        return result

    def paint_tint(spot, tints=None):
        components, apply = spot
        if tints is None:
            tints = (1,) * components
        if len(tints) != components:
            raise ColorConversionError("Nesouhlasí počet složek přímé barvy v PDF.")
        return apply(tints)

    def walk(obj, resources):
        if obj.objgen in visited:
            return False
        visited.add(obj.objgen)
        spots = {}
        for name, color_space in resources.get("/ColorSpace", {}).items():
            if not isinstance(color_space, pikepdf.Array) or len(color_space) not in (4, 5):
                continue
            kind, inks, alternate, function = color_space[:4]
            if alternate != device:
                continue
            if (kind == pikepdf.Name.Separation and len(color_space) == 4 and inks != pikepdf.Name("/None")
                    and isinstance(function, pikepdf.Dictionary) and function.get("/FunctionType") == 2
                    and len(function.get("/C0", [])) == len(function.get("/C1", [])) == channels):
                spots[name] = 1, partial(process_tint, function)
            elif kind == pikepdf.Name.DeviceN and (table := _device_n_gray_table(color_space)):
                spots[name] = table

        changed = False
        if spots:
            stack = []
            stroke = fill = None
            rewritten = []
            local_change = False
            for instr in pikepdf.parse_content_stream(obj):
                args, op = instr
                command = str(op)
                if command == "q":
                    stack.append((stroke, fill))
                elif command == "Q" and stack:
                    stroke, fill = stack.pop()
                elif command == "CS":
                    stroke = spots.get(str(args[0]))
                    if stroke is not None:
                        instr = (paint_tint(stroke), pikepdf.Operator(paints[1]))
                        local_change = True
                elif command == "cs":
                    fill = spots.get(str(args[0]))
                    if fill is not None:
                        instr = (paint_tint(fill), pikepdf.Operator(paints[0]))
                        local_change = True
                elif command in ("SC", "SCN") and stroke is not None:
                    instr = (paint_tint(stroke, args), pikepdf.Operator(paints[1]))
                    local_change = True
                elif command in ("sc", "scn") and fill is not None:
                    instr = (paint_tint(fill, args), pikepdf.Operator(paints[0]))
                    local_change = True
                elif command in ("G", "RG", "K"):
                    stroke = None
                elif command in ("g", "rg", "k"):
                    fill = None
                rewritten.append(instr)
            if local_change:
                content = pikepdf.unparse_content_stream(rewritten)
                if obj.get("/Type") == pikepdf.Name.Page:
                    obj.Contents = pdf.make_stream(content)
                else:
                    obj.write(content)
                changed = True

        children = list(resources.get("/XObject", {}).values())
        children += list(resources.get("/Pattern", {}).values())
        for graphic in resources.get("/ExtGState", {}).values():
            mask = graphic.get("/SMask")
            if isinstance(mask, pikepdf.Dictionary) and "/G" in mask:
                children.append(mask["/G"])
        for child in children:
            if isinstance(child, pikepdf.Stream) and "/Resources" in child:
                changed = walk(child, child.Resources) or changed
        return changed

    changed = False
    for page in pdf.pages:
        changed = walk(page.obj, page.obj.get("/Resources", {})) or changed
    return changed


def attach_gray_output_intent(pdf, data, label):
    stream = pdf.make_stream(data, N=1, Alternate=pikepdf.Name.DeviceGray)
    pdf.Root.OutputIntents = pikepdf.Array([pdf.make_indirect(pikepdf.Dictionary(
        Type=pikepdf.Name.OutputIntent, S=pikepdf.Name.GTS_PDFX,
        OutputConditionIdentifier="CUSTOM_GRAY", OutputCondition=label,
        Info=label, DestOutputProfile=stream,
    ))])
