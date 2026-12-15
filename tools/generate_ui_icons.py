"""Build 4× alpha masks for Win32 from the original v3.26 SVG symbols."""

from pathlib import Path
from tempfile import TemporaryDirectory
import json
import re
import subprocess

ROOT = Path(__file__).resolve().parents[1]
DOCS = ROOT / "docs" / "pracovni"
ATLAS = ROOT / "assets" / "ui_icons"
EXTRA_ICONS = {
    "i-collapse_both_docks": ROOT / "assets" / "ui_collapse_both_docks.png",
    "i-restore_both_docks": ROOT / "assets" / "ui_restore_both_docks.png",
    "i-zoom_1_1": ROOT / "assets" / "ui_zoom_1_1.png",
    "i-toggle_grid": ROOT / "assets" / "ui_toggle_grid.png",
    "i-snap_magnet": ROOT / "assets" / "ui_snap_magnet.png",
    "i-nav_bookmarks": ROOT / "assets" / "ui_nav_bookmarks.png",
    "i-open_document": ROOT / "assets" / "ui_open_document.png",
    "i-history": ROOT / "assets" / "ui_history.png",
    "i-save_copy": ROOT / "assets" / "ui_save_copy.png",
    "i-export": ROOT / "assets" / "ui_export.png",
    "i-print": ROOT / "assets" / "ui_print.png",
    "i-copy": ROOT / "assets" / "ui_copy.png",
    "i-paste": ROOT / "assets" / "ui_paste.png",
    "i-delete": ROOT / "assets" / "ui_delete.png",
    "i-toggle_guides": ROOT / "assets" / "ui_toggle_guides.png",
    "i-cut": ROOT / "assets" / "ui_cut.png",
    "i-select_all": ROOT / "assets" / "ui_select_all.png",
    "i-align_left": ROOT / "assets" / "ui_align_left.png",
    "i-align_center": ROOT / "assets" / "ui_align_center.png",
    "i-align_right": ROOT / "assets" / "ui_align_right.png",
    "i-align_justify": ROOT / "assets" / "ui_align_justify.png",
    "i-bold": ROOT / "assets" / "ui_bold.png",
    "i-italic": ROOT / "assets" / "ui_italic.png",
    "i-underline": ROOT / "assets" / "ui_underline.png",
    "i-strikethrough": ROOT / "assets" / "ui_strikethrough.png",
    "i-small_caps": ROOT / "assets" / "ui_small_caps.png",
    "i-baseline_up": ROOT / "assets" / "ui_baseline_up.png",
    "i-superscript": ROOT / "assets" / "ui_superscript.png",
    "i-subscript": ROOT / "assets" / "ui_subscript.png",
    "i-duplicate": ROOT / "assets" / "ui_duplicate.png",
    "i-page_previous": ROOT / "assets" / "ui_page_previous.png",
    "i-page_next": ROOT / "assets" / "ui_page_next.png",
    "i-fullscreen": ROOT / "assets" / "ui_fullscreen.png",
    "i-open_folder": ROOT / "assets" / "ui_open_folder.png",
    "i-nav_help": ROOT / "assets" / "ui_nav_help.png",
    "i-rotate_left": ROOT / "assets" / "ui_rotate_left.png",
    "i-rotate_right": ROOT / "assets" / "ui_rotate_right.png",
    "i-move_up": ROOT / "assets" / "ui_move_up.png",
    "i-move_down": ROOT / "assets" / "ui_move_down.png",
    "i-guide_eye": ROOT / "assets" / "ui_guide_eye.png",
    "i-guide_eye_off": ROOT / "assets" / "ui_guide_eye_off.png",
    "i-guide_lock": ROOT / "assets" / "ui_guide_lock.png",
    "i-image_edit": ROOT / "assets" / "ui_image_edit.png",
    "i-group_objects": ROOT / "assets" / "ui_group_objects.png",
    "i-nav_forms": ROOT / "assets" / "ui_nav_forms.png",
    "i-word_spacing": ROOT / "assets" / "ui_word_spacing.png",
    "i-paragraph_spacing": ROOT / "assets" / "ui_paragraph_spacing.png",
    "i-indent_increase": ROOT / "assets" / "ui_indent_increase.png",
    "i-hand": ROOT / "assets" / "ui_hand.png",
    "i-convert_gray": ROOT / "assets" / "ui_convert_gray.png",
    "i-convert_k": ROOT / "assets" / "ui_convert_k.png",
    "i-color_profile": ROOT / "assets" / "ui_color_profile.png",
    "i-indent_decrease": ROOT / "assets" / "ui_indent_decrease.png",
}
# Keep existing slots unchanged; these five masks form a separate strip.
STEP82_SYMBOLS = ("i-font_size_down", "i-font_size_up", "i-regular", "i-ocr_region", "i-signature_verify")
STEP97_SYMBOLS = ("i-font_width", "i-line_spacing", "i-letter_spacing")
TILE_SIZE = 96
SYMBOLS = (
    "cursor", "fit_page", "fit_width", "language", "lasso", "nav_file", "nav_merge_pdf", "nav_objects",
    "nav_ocr", "nav_page_order", "nav_search_pdf", "nav_separations",
    "nav_settings", "nav_signature", "nav_split_pdf", "nav_text", "nav_thumbnails", "nav_view", "panel_right", "paragraph",
    "rect_select", "redo", "save", "search", "settings_interface", "side_by_side", "text_caret",
    "undo", "view_continuous", "view_pages",
    "zoom_in", "zoom_out", "text_box", "image_crop",
)


def main():
    reference = (DOCS / "rozhrani" / "cely_vizual_v3.26.html").read_text(encoding="utf-8")
    original_tags = {
        re.search(r'\bid="(i-[^"]+)"', item)[1]: item
        for item in re.findall(r'<symbol\b[^>]*\bid="i-[^"]+"[^>]*>.*?</symbol>', reference, re.S)
    }
    ids = ["i-" + name for name in SYMBOLS]
    registry = json.loads((DOCS / "mapa_ikon_FINAL_v6.0.json").read_text(encoding="utf-8"))
    approved = {item["symbol"] for item in registry["icons"]}
    # The reference draws this icon inline in the toolbar instead of the SVG registry.
    quick_mode = re.search(
        r'<button\b[^>]*\bid="themeQuickToggle"[^>]*>\s*<svg\b[^>]*\bviewBox="([^"]+)"[^>]*>(.*?)</svg>',
        reference, re.S)
    if not quick_mode:
        raise ValueError("Missing the original light/dark icon")
    mode_id = "i-theme_quick_inline"
    original_tags[mode_id] = f'<symbol id="{mode_id}" viewBox="{quick_mode[1]}">{quick_mode[2]}</symbol>'
    ids.append(mode_id)
    ids.extend("i-" + name for name in (
        "crop_mask", "background_mask", "mask_move_content", "mask_aspect_lock", "mask_invert", "crossing_selection",
        "guide_unlock",
    ))
    for name in [*ids, *EXTRA_ICONS, *STEP82_SYMBOLS, *STEP97_SYMBOLS]:
        if name == mode_id:
            continue
        if name not in original_tags or name not in approved:
            raise ValueError(f"Missing or unapproved icon: {name}")
    width = 24 * len(ids)
    definitions = "".join(original_tags[name] for name in ids)
    tiles = "".join(f'<use x="{24 * index}" width="24" height="24" xlink:href="#{name}"/>'
                    for index, name in enumerate(ids))
    svg = (f'<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" '
           f'width="{width}" height="24" viewBox="0 0 {width} 24">'
           f'<defs>{definitions}</defs>{tiles}</svg>')
    with TemporaryDirectory() as folder:
        source = Path(folder) / "atlas.svg"
        source.write_text(svg, encoding="utf-8")
        subprocess.run(["inkscape", str(source), "--export-type=png",
                        f"--export-filename={ATLAS.with_suffix('.png')}",
                        f"--export-width={TILE_SIZE * len(ids)}"], check=True)
        # Generate the extra masks with the same renderer; preserve the base atlas.
        for name, output in EXTRA_ICONS.items():
            extra_svg = (
                '<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" '
                'width="24" height="24" viewBox="0 0 24 24"><defs>'
                + original_tags[name] + '</defs><use x="0" width="24" height="24" '
                f'xlink:href="#{name}"/></svg>'
            )
            source.write_text(extra_svg, encoding="utf-8")
            subprocess.run(["inkscape", str(source), "--export-type=png",
                            f"--export-filename={output}",
                            f"--export-width={TILE_SIZE}"], check=True)
        step82_width = 24 * len(STEP82_SYMBOLS)
        step82_defs = "".join(original_tags[name] for name in STEP82_SYMBOLS)
        step82_tiles = "".join(
            f'<use x="{24 * index}" width="24" height="24" xlink:href="#{name}"/>'
            for index, name in enumerate(STEP82_SYMBOLS))
        step82_svg = (
            '<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" '
            f'width="{step82_width}" height="24" viewBox="0 0 {step82_width} 24">'
            f'<defs>{step82_defs}</defs>{step82_tiles}</svg>')
        source.write_text(step82_svg, encoding="utf-8")
        subprocess.run(["inkscape", str(source), "--export-type=png",
                        f"--export-filename={ROOT / 'assets' / 'ui_step82.png'}",
                        f"--export-width={TILE_SIZE * len(STEP82_SYMBOLS)}"], check=True)
        metric_width = 24 * len(STEP97_SYMBOLS)
        metric_defs = "".join(original_tags[name] for name in STEP97_SYMBOLS)
        metric_tiles = "".join(
            f'<use x="{24 * index}" width="24" height="24" xlink:href="#{name}"/>'
            for index, name in enumerate(STEP97_SYMBOLS))
        source.write_text(
            f'<svg xmlns="http://www.w3.org/2000/svg" xmlns:xlink="http://www.w3.org/1999/xlink" width="{metric_width}" height="24" viewBox="0 0 {metric_width} 24">'
            f'<defs>{metric_defs}</defs>{metric_tiles}</svg>', encoding="utf-8")
        subprocess.run(["inkscape", str(source), "--export-type=png",
                        f"--export-filename={ROOT / 'assets' / 'ui_step97.png'}",
                        f"--export-width={TILE_SIZE * len(STEP97_SYMBOLS)}"], check=True)
    ATLAS.with_suffix(".json").write_text(
        json.dumps({"tile_size": TILE_SIZE, "symbols": ids}, indent=2) + "\n", encoding="utf-8")


if __name__ == "__main__":
    main()
