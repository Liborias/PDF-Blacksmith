# START PRO CODEX — PDF Blacksmith v6.0

**Od kroku 320 (28. 12. 2026)** pokračuj z aktuálního HEAD `chatgpt/ui-review`. Je to jediná výchozí větev pro oba agenty. Změny textu i vrstev z kroků 318 jsou již zahrnuté. Větve `chatgpt/layers-318`, `codex/ui-palette-v6` a `integration/exe-magnet` po sjednocení slouží jako referenční body. Starší pokyny o oddělených větvích použij pouze při novém souběžném vývoji. Před zápisem ověř HEAD a případné novější změny druhého agenta. Bez nového souhlasu autora nesestavuj EXE ani neměň BUILD_REQUEST.

**Toto je jediné aktuální vstupní zadání.** Staré iniciační dokumenty a historická specifikace v5.0 byly **nahrazeny** jednotnou vydanou sadou 25. listopadu 2026.

## Nejdříve a pouze tyto dokumenty
1. [CODEX_MASTER_v6.0.md](CODEX_MASTER_v6.0.md) — veškerá závazná pravidla projektu, chování UI, ochrany funkcí a PDF.
2. [CODEX_IMPLEMENTACNI_PLAN_v6.0.md](CODEX_IMPLEMENTACNI_PLAN_v6.0.md) — **nové pořadí: rozhraní před formuláři**.
3. [mapa_ikon_FINAL_v6.0.md](mapa_ikon_FINAL_v6.0.md) + [strojový JSON](mapa_ikon_FINAL_v6.0.json).
4. [mapa_barev_FINAL_v6.0.md](mapa_barev_FINAL_v6.0.md) + [strojový JSON](mapa_barev_FINAL_v6.0.json).
5. [mapa_zkratek_FINAL_v6.0.md](mapa_zkratek_FINAL_v6.0.md) + [strojový JSON](mapa_zkratek_FINAL_v6.0.json).
6. [i18n/ui_catalog_FINAL_v6.0.json](i18n/ui_catalog_FINAL_v6.0.json), případně [CSV](i18n/ui_catalog_FINAL_v6.0.csv) — **stabilní** CZ/EN klíče.
7. **Jediný referenční HTML prototyp**: [rozhrani/cely_vizual_v3.26.html](rozhrani/cely_vizual_v3.26.html).

Historické dokumenty v3.x/v4.x/v5.x včetně „specifikace_Codex_v5.0.md“, „F1_plan_implementace.md“, „plan_rozsireni_v2.0.md“ a starých map nejsou konkurenční instrukce. **Codex je nemá procházet, porovnávat ani slučovat** při běžném vývoji. Pouze pokud se řeší konkrétní provenience či chybějící fakt, lze se na ně obrátit; aktuální rozhodnutí už jsou v master v6.0. Audit rozporů [CODEX_KONSOLIDACE_ROZPORU_v6.0.md](CODEX_KONSOLIDACE_ROZPORU_v6.0.md) je pro kontrolu, ne další variantu zadání.

## Aktuální převzetí 1. 12. 2026
Před zahájením práce načti také [START ChatGPT](chatgpt/START.md) a poslední zápisy [HANDOFF](chatgpt/HANDOFF.md) **na větvi `chatgpt/ui-review`**. Aktuální hierarchie C0–C5 je na začátku [implementačního plánu](CODEX_IMPLEMENTACNI_PLAN_v6.0.md). Tato hierarchie řídí rozdělení práce; ChatGPT pokračuje v UI, Codex řeší složité funkční bloky. Porovnej obě pracovní větve a nepublikované lokální změny, navrhni integraci, nic neslučuj bez souhlasu. Uživatel připouští větší ucelené dávky Codexu po schválení rozsahu, s dílčími testy/commity a předáním; další dávka vyžaduje souhlas. F1 stále pozastaveno.

## První pracovní postup
1. Ověř skutečný stav větví main, chatgpt/ui-review a codex/ui-palette-v6, změny a novější commity, rozpracované soubory, zejména již započaté F1/formuláře. Nic nemazat, nedělat reset, nepoškozovat práci.
2. Prostuduj **existující produkční Go/Win32/PDFium kód a základní kořenové PLAN.md / NAVOD.md** jen za účelem technické inventury. **HTML v3.26 není implementace**.
3. Připrav přehled aktuálního **UI**: již fungující/částečné/plánované, rozdíly proti schválenému prototypu, rizika a testy.
4. Navrhni bezpečnou integraci větví a první konkrétní ucelenou dávku podle C0–C5 (doporučená C1 typografie). F1 je obsahově schválené, ale **v této chvíli má nižší prioritu a nepokračuje se v jeho implementaci**. F2 a import dat jsou návrhy.
5. **Dokud uživatel konkrétní krok neschválí, nic neimplementuj, neupravuj, necommituj ani neposílej na GitHub.**

## Ochrana architektury
Zachovat Go/Win32, PDFium a všechny existující nástroje včetně separací, OCR, objektů, textu, ukládání, podpisů, historie, AutoRecover a formulářových widgetů. Nevytvářet náhradní „jednodušší PDF editor“. Nové barvy a ikony jsou UI, nikoliv zápis do PDF. Nevykonávat PDF JavaScript ani neexportovat citlivá data.

**První odpověď uživateli:** rozdílový audit obou větví a rozpracovaných změn, rizika/kolize, návrh integrace a první konkrétní dávky Codexu — bez vlastních commitů.

## Společné sestavení (3. 12. 2026)
Před každým pracovním EXE načti a dodržuj aktuální [BUILD_COORDINATION.md na větvi chatgpt/ui-review](https://github.com/Liborias/PDF-Blacksmith/blob/chatgpt/ui-review/docs/pracovni/chatgpt/BUILD_COORDINATION.md). EXE musí obsahovat dokončené ověřené změny obou pracovních větví. Nepřerušuj aktuální schválenou dávku; před sestavením předlož bezpečný integrační návrh. Bez schválení žádné sloučení či přepis větví.
