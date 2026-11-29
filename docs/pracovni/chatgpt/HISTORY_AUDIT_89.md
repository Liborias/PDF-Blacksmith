# Krok 89 — datový model skutečné Historie úprav

Zdrojový stav: 44136bd294de92a54de67b2a142879982911bacb. Audit pouze existujících skutečných dat, bez nových změn PDF.

- `viewer_windows.go`: pageEdit obsahuje předchozí pořadí, rotace, záložky nebo draftBase; undo() přesouvá aktuální dokumentovou verzi do tab.redo a vrací poslední edit.
- `ocr_windows.go`: applyDocumentDraft nahradí history jedním záznamem s draftBase obsahujícím starší historii; nelze tedy zobrazovat jen len(v.history). Známé akce ocr, insert_pages, text_edit, object_edit. Další akce dostanou obecný popis.
- `history_windows.go`: redoDocument bere poslední položku redo; nová změna přes dropRedo ruší redo větev. Model nesmí soubory draftů držet, mazat ani vytvářet.
- `document_commands_windows.go`, `canvas_history_windows.go`: běžné Undo/Redo nejprve respektuje inline historii, poté výběry a teprve poté historii dokumentu. Výběr či rozepsaný text nejsou uloženými změnami PDF.
- `document_tabs_windows.go`: redo patří jednotlivé záložce; číst pouze aktivní dokument, v duálním zobrazení také pouze aktivní.
- `pages_windows.go`: stejný rememberOrder ukládá přesun i odstranění stran; rozlišit podle skutečné změny počtu.
- `bookmarks_windows.go`: záložky mají vlastní snapshot v pageEdit.

## Model a pravidla UI

Chronologický seznam nejstaršího dosažitelného stavu, aplikovaných kroků, právě aktuálního stavu a kroků dostupných přes Redo. draftBase se prochází přesně podle návaznosti undo, ne jako plochý seznam; každá redo verze představuje jediný krok. Nejsou zaznamenány časové údaje ani spolehlivý bod uložení pro každou verzi, nevymýšlet je. Nejstarší dosažitelný stav není nutně otevřením PDF.

Krok 89 přidává čistou projekci a Windows adaptér (read-only), nikoli již viditelný panel. Krok 90: zapojit sdílený pravý slot, ouško, menu Úpravy, skutečný seznam, lokalizaci a aktualizaci po změně. Samotné kliknutí na řádek nejprve pouze vybere řádek, nemění PDF. Jednokroková tlačítka mají jednoznačně dokumentový rozsah; pokud je aktivní neukončená inline editace nebo historie výběru, nepřeskakovat ji skrytě. Pro bezpečné skoky mezi více stavy nejprve samostatně ověřit transakce, zámky, chování při chybě a platnost draftů; nepoužívat přímé přiřazení snapshotu. Automatická obnova není doložena tímto modelem, nezobrazovat fiktivní stav či čas.

Bez mezilehlého sestavení. Před finálním EXE provést nativní integrační audit.
