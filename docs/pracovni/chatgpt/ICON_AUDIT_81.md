# Krok 81 — inventura ikonového atlasu

Datum 29. 11. 2026. Zdrojový HEAD: 4d98faed8c2bf4a6e84c66e4bb791a0d99d9485a. Audit, bez produkčních změn a bez sestavení EXE.

## Úplná inventura registrů

- Mapa FINAL v6.0: 155 unikátních symbolů.
- HTML v3.26: 155 unikátních definic symbol; množiny totožné.
- Win32: 41 základních dlaždic (včetně samostatné inline ikony rychlé změny tématu) + 39 přidaných masek = 80, z toho 79 ve schválené mapě.
- 76 schválených HTML symbolů zatím v atlasu není. Jejich absence sama o sobě není chyba ani oprávnění k implementaci nové funkce.
- Zkontrolována shoda pořadí základního indexu s generátorem, seznamu přídavných masek s embed deklaracemi a existence jejich souborů v Git tree. Neověřen obsah PNG, alfa masky ani shoda tvaru renderováním.

## Přímé kandidáty pro krok 82

| Schválený symbol | Existující ID | Akce | Současné provedení |
|---|---|---|---|
| i-font_size_down | idTextSmaller | Zmenšení písma | ručně kreslené A− |
| i-font_size_up | idTextLarger | Zvětšení písma | ručně kreslené A+ |
| i-regular | idTextRegular | Regular | ručně kreslené R |
| i-ocr_region | idTextOCR | OCR výběru | ručně kreslený rámeček s A |
| i-signature_verify | idVerify | Ověření podpisu | obecná lupa i-search |

Další konkrétní korektura: chrome_windows.go používá u idFullscreen symbol i-panel_right; existující i-fullscreen je významově správný. Prověřit, zda se tato starší cesta skutečně vykresluje, a sjednotit ji.
Šipky nabídek hodnot velikosti, šířky, řádkování a trackingu ponechat jako šipky, nejsou to přímé příkazy změny vlastnosti. Oko a zámek OCG pouze indikují stav. Pro ořezové geometrické tvary nezavádět nový neschválený symbol.

## Všechny schválené symboly bez nativní masky (76)

### Objekty

`i-align_objects_center`, `i-ungroup_objects`

### Text a výběr

`i-baseline_down`, `i-baseline_up`, `i-small_caps`, `i-subscript`, `i-superscript`, `i-text_color`, `i-text_outline`, `i-word_spacing`

### Ostatní

`i-batch_queue`, `i-compare_overlay`, `i-document_properties`, `i-eyedropper`, `i-font_family`, `i-font_size`, `i-font_size_down`, `i-font_size_up`, `i-font_width`, `i-highlight`, `i-indent_decrease`, `i-indent_increase`, `i-kerning`, `i-letter_spacing`, `i-line_spacing`, `i-measure_distance`, `i-new_document`, `i-ocr_region`, `i-paragraph_spacing`, `i-preflight_run`, `i-regular`, `i-signature_verify`, `i-strikethrough`, `i-stroke_width`

### Separace a barvy

`i-color_profile`, `i-convert_gray`, `i-convert_k`, `i-fill_color`, `i-overprint_preview`, `i-print_preview`, `i-spot_color`, `i-tac_measure`

### Poznámky

`i-comment`, `i-note_edit`, `i-note_filter`, `i-note_hide`, `i-note_reply`, `i-note_show`, `i-sticky_note`

### Formuláře

`i-form_checkbox`, `i-form_dropdown`, `i-form_edit`, `i-form_fill`, `i-form_properties`, `i-form_radio`, `i-form_required`, `i-form_text_field`, `i-form_validate`

### Vodítka a snap

`i-guide_group`, `i-guide_trash`, `i-guide_ungroup`, `i-guide_unlock`, `i-snap_magnet`, `i-toggle_rulers`

### Stránky a zobrazení

`i-merge_pages`, `i-page_delete`, `i-page_extract`, `i-page_insert`, `i-page_range`, `i-page_replace`, `i-split_pages`

### Navigace

`i-nav_batch`, `i-nav_compare`, `i-nav_measure`, `i-nav_notes`, `i-nav_preflight`

## Známé symboly bez SVG definice

- `i-panel_left` — needs_html_audit_not_a_product_command
- `i-arrow_line` — needs_html_audit_not_a_product_command
- `i-transform_object` — needs_html_audit_not_a_product_command
- `i-plate_all` — needs_html_audit_not_a_product_command
- `i-plate_single` — needs_html_audit_not_a_product_command

## Rozsah kontroly zdrojů

Cíleně přečteno 29 produkčních souborů s hlavními mapováními ikon, nástroji a pomocnými panely:

`text_ui_windows.go`, `file_view_icons_windows.go`, `command_bar_windows.go`, `navigation_windows.go`, `tools_windows.go`, `workspace_windows.go`, `object_windows.go`, `object_crop_windows.go`, `typography_windows.go`, `viewer_windows.go`, `pages_windows.go`, `text_windows.go`, `document_commands_windows.go`, `file_menu_windows.go`, `interface_settings_windows.go`, `theme_windows.go`, `ocr_windows.go`, `merge_windows.go`, `split_windows.go`, `print_windows.go`, `bookmarks_windows.go`, `search_windows.go`, `layers_windows.go`, `layer_state_visual.go`, `layout_aids_windows.go`, `side_panels_windows.go`, `thumbnail_context_windows.go`, `history_windows.go`, `chrome_windows.go`

Úplný průchod všemi 111 kořenovými produkčními Go soubory v jednom volání překročil limit konektoru. Cílená kontrola neprokazuje úplné pokrytí všech dynamických přiřazení. Při dalším kroku doplnit automatickou kontrolu odkazů a nativních masek, pokud dostupné nástroje umožní. Nové ikony nevymýšlet; použít originální schválené SVG. Zachovat příkazy a jejich význam.

## Aktualizace po kroku 82

Pět prioritních masek doplněno do `assets/ui_step82.png`, registrace v `ui_icon_atlas.go`, generátor `tools/generate_ui_icons.py`. Přiřazení existujícím akcím, korektura fullscreen. Aktuálně 85 masek celkem, 84 symbolů z mapy; 71 bez masky. Bez nových funkcí. Původní inventura výše je historický stav na konci 81.
