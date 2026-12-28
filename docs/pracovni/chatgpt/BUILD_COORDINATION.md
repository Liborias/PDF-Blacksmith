# PDF Blacksmith — společné sestavení ChatGPT a Codexu (3. 12. 2026)

**Od kroku 320 (28. 12. 2026)** pokračuj z aktuálního HEAD `chatgpt/ui-review`. Je to jediná výchozí větev pro oba agenty. Změny textu i vrstev z kroků 318 jsou již zahrnuté. Větve `chatgpt/layers-318`, `codex/ui-palette-v6` a `integration/exe-magnet` po sjednocení slouží jako referenční body. Starší pokyny o oddělených větvích použij pouze při novém souběžném vývoji. Před zápisem ověř HEAD a případné novější změny druhého agenta. Bez nového souhlasu autora nesestavuj EXE ani neměň BUILD_REQUEST.

Schválený požadavek autora: pracovní EXE má obsahovat dokončené ověřené úkoly z obou pracovních větví. Toto pravidlo doplňuje START a hierarchii C0–C5, nikoliv nahrazuje produktovou specifikaci. Nepřerušovat rozpracovaný schválený úkol.

## Pravidla před každým pracovním EXE
- Zdroje: aktuální vzdálené HEAD `chatgpt/ui-review` a `codex/ui-palette-v6`; zkontrolovat i lokální nezapsanou práci. Načíst aktuální START/HANDOFF obou týmů, výsledky CI a poslední společný sestavovací milník.
- Zapsat konkrétní SHA, merge-base a rozdíly obou větví. Vymezit zahrnuté dokončené ověřené kroky, závislosti, otevřené kroky a případné výjimky. CI success není důkaz manuálně ověřeného GUI. Neaktivovat nedokončené funkce chráněné gates.
- Předložit autorovi návrh integrace a konfliktní soubory; bez schválení neslučovat. Po schválení vytvořit obnovitelný bod a samostatnou integrační/sestavovací větev, např. `integration/exe-<milnik>`. Pracovní větve a main nepřepisovat, bez force-push/reset. Nevynechávat dokončené kroky ChatGPT jen proto, že nejsou na větvi Codexu.
- Integrovat ověřené změny obou větví se zachováním všech závislostí a historie; pokud aktuální HEAD obsahují další rozpracované změny, bezpečně určit příslušný testovaný prefix nebo explicitně schválenou kombinaci. Není dovoleno použít neověřenou kombinaci či tiše vypustit dokončený krok. Konflikty řešit po jednotlivých funkcích a zachovat obě implementace; obzvlášť atlas ikon, lokalizační katalogy, workspace/dispatcher, text a historii.
- Spustit společnou kompilaci Windows, regresní testy, ochranu integrity PDF, kontrolu artefaktu a smoke test podle dostupnosti. Chybějící manuální testy uvést. Sestavit EXE pouze ze společného integračního commitu, nikoliv z izolované větve. Při chybě opravit stejný milník.
- Předat odkaz na ověřený artefakt, SHA obou zdrojů, integrační SHA, zahrnuté kroky, výjimky, testy a stav čítače. Nový společný milník zaznamenat do obou HANDOFF po koordinaci; neprohlašovat automaticky vzdálenou větev za sloučenou.
- Nadále sestavení až na konci uceleného úkolu a po nejméně osmi dokončených číslovaných krocích od posledního sestavení, pokud autor výslovně neschválí výjimku. Nezapočítávat dokumentaci, opravy a nedokončené podkroky. F1 pozastaveno; role C0–C5 beze změny.

Aktuální autoritativní verze tohoto dokumentu je na větvi `chatgpt/ui-review`: https://github.com/Liborias/PDF-Blacksmith/blob/chatgpt/ui-review/docs/pracovni/chatgpt/BUILD_COORDINATION.md
