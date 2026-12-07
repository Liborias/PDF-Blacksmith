# Schválený integrační úkol pro Codex — 3. 12. 2026

Autor schválil integraci a předání Codexu. Nepřerušovat aktuální schválenou dávku; dokončit ji bezpečně, zachovat lokální práci a před integrací ověřit, zda nové implementační commity mění schválený rozsah. Pokud ano, předložit aktualizovaný rozsah autorovi. F1 pozastaveno.

Načíst živé START.md, HANDOFF.md, BUILD_COORDINATION.md, INTEGRATION_PROPOSAL_GUIDES.md na chatgpt/ui-review a vlastní Codex START/HANDOFF, AGENTS.md a závazné v6.0 zadání.

## Schválené zdroje
- ChatGPT: `9f0602f5b3531977f201468ddd56f4a665c5af30`
- Codex: `c69a5e2448681ff5d35dea12636e0ab086ce199a`
- merge-base: `d01753be63e0bed719245b559d0376f8b62731d8`
- integrační větev: `integration/exe-guides-c1-c2-1` (již existuje, výchozí HEAD 9f0602f5).
- draft PR #3: https://github.com/Liborias/PDF-Blacksmith/pull/3 (Codex -> integrační větev; mergeable=false při vytvoření).
- CI aktivace vodítek 47134107105 success. Čítač ChatGPT 13/8 od EXE 275.
- Ověřeno: mezi 9f0602f5 a bda089924e5de7fc27d43e8d7b397ce2ff3d38d8 jsou pouze 4 přidané řádky v HANDOFF.md. Další dokumentační commity nemění schválené zdrojové SHA.

## Bezpečný postup
1. Ověřit git status, vzdálené HEAD, stav PR a lokální nepublikované změny; nevynucovat stash/reset ani změnu aktuálního worktree. Vytvořit samostatný worktree na integrační větvi, pokud není již obsazena. Ověřit její výchozí SHA, při změně nerebasovat ani nepřepisovat, nejprve audit.
2. Ve worktree spustit git merge --no-ff --no-commit c69a5e2448681ff5d35dea12636e0ab086ce199a z výchozího 9f0602f5. Zaznamenat skutečné konflikty (git diff --name-only --diff-filter=U). Zachovat obě funkce a rodiče; neprovádět plošné ours/theirs ani slepě aplikovat starý integrační patch.
3. Zkontrolovat všech deset překryvů dle INTEGRATION_PROPOSAL_GUIDES: engine.py, ocr_windows.go, reader_damage_windows.go, runtime_windows.go, ui_icon_atlas.go, ui_text_test.go, viewer_windows.go, workspace_windows.go, katalog JSON a CSV. Sjednotit stabilní lokalizační klíče, paritu a skutečný počet, zachovat explicitní testy obou větví, atlas a obě testovací guide gates. Zachovat typografii C1.1–C1.9, C2.1, pracovní zámky/viditelnost, export a vodítka.
4. Zkontrolovat celý diff proti oběma rodičům, žádné nevyřešené konflikty, žádný únik pracovních stavů do PDF. Zkontrolovat workflow spouštěče, aby push integrace nevyvolal předčasné EXE. Spustit dostupné Go Linux/Windows testy, Wine smoke, PDF kontroly textu/objektů/vrstev/záložek/renderu a bezpečného exportu (včetně pikepdf/Ghostscript podle dostupnosti), ověřit separační/tiskový rastr bez vodítek a pracovního skrytí. Zaznamenat konkrétní příkazy, výsledky a neprovedené testy. Nezaměnit Wine za fyzickou Windows kontrolu.
5. Po PASS vytvořit skutečný merge commit se dvěma rodiči, ověřit je a pushnout pouze integrační větev fast-forward bez force. Při chybě nepředstírat úspěch, popsat blokery. Main, chatgpt/ui-review a codex/ui-palette-v6 nepřepisovat integračním stavem; žádný merge do nich. PR #3 může po dosažení společné historie změnit stav, zkontrolovat a zaznamenat.
6. Na integrační větvi uložit report s rodičovskými SHA, merge SHA, seznamem konfliktů a řešení, testy, otevřenými riziky a stavem workflow. Předat odkaz autorovi a ChatGPT; koordinovat aktualizaci HANDOFF obou týmů, nepřepisovat jejich historii. Žádné finální EXE v tomto kroku. ChatGPT ověří výsledek a navrhne samostatný sestavovací krok dle BUILD_COORDINATION.
7. Čítač 13/8 zůstává do ověřeného společného EXE. Vrátit se k vlastnímu schválenému plánu až po předání, bez poškození lokální práce.

## Omezení
GitHub konektor ChatGPT čte i zapisuje, ale lokální Git worktree Codexu není z něj dostupný. Manuální Windows smoke a PDF export/render bez vodítek zůstávají otevřené do prokazatelného ověření. Žádné automatické vydání.
