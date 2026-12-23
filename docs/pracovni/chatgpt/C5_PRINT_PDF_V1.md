# C5 · Sestavení tiskových listů PDF podle plánu v1

Po převzetí úkolu od Libora dokonči na větvi `codex/ui-palette-v6` cestu od ověřeného plánu po kontrolovanou kopii PDF. Výsledkem má být skutečný výstup z enginu, reprodukovatelný integrační test a popis volání pro Win32. Předchozí schválenou práci nejprve bezpečně dokonči.

## Výchozí stav a hranice práce

Dne 15. 12. 2026 porovnány UI `e6f4e570d1c25b326cf699b192cb31cf31890e7a` a Codex `bd3b9ec0ce6073aed9828b35c72b06c71f9e1421`. Zkontroluj aktuální stav, lokální změny, AGENTS.md, předání a specifikace v6.0. Pokud přibyla implementace, nejprve ověř její pokrytí testy. Zachovej stávající postup převodu, průběh operace, kontroly K a práci s DeviceN. Neupravuj main, chatgpt/ui-review, integraci, F1 ani tiskový dialog. Bez resetu, force-push, merge a EXE. Platí [koordinace sestavení](BUILD_COORDINATION.md).

UI zajišťuje volby, náhled, sestavení JSON, zrušení přípravy a pozdější zapojení cílového dialogu. C5 odpovídá za příjem, validaci, sestavení, převod a bezpečné zveřejnění kopie. Neaktivuj tlačítko ukládání. Při nepodporované verzi vrať chybu bez náhradního exportu původních stránek.

## Podklady

- UI má [typy a kodér](https://github.com/Liborias/PDF-Blacksmith/blob/e6f4e570d1c25b326cf699b192cb31cf31890e7a/print_pdf_request.go), [geometrii](https://github.com/Liborias/PDF-Blacksmith/blob/e6f4e570d1c25b326cf699b192cb31cf31890e7a/print_pdf_plan.go), [zachycení stavu](https://github.com/Liborias/PDF-Blacksmith/blob/e6f4e570d1c25b326cf699b192cb31cf31890e7a/print_preview_windows.go) a [test shody](https://github.com/Liborias/PDF-Blacksmith/blob/e6f4e570d1c25b326cf699b192cb31cf31890e7a/print_nup_test.go).
- Vstup tvoří [source.pdf](https://github.com/Liborias/PDF-Blacksmith/blob/e6f4e570d1c25b326cf699b192cb31cf31890e7a/testdata/print_pdf_v1/source.pdf) a [request.json](https://github.com/Liborias/PDF-Blacksmith/blob/e6f4e570d1c25b326cf699b192cb31cf31890e7a/testdata/print_pdf_v1/request.json). Zachovej původní bajty PDF. SHA-256 je `28bc1766bc7aa4b6d01d2851cdbcf4f16f736caf54e4ab9678bf7de6d9ebc281`.
- [Očekávaný výsledek a tolerance](https://github.com/Liborias/PDF-Blacksmith/blob/e6f4e570d1c25b326cf699b192cb31cf31890e7a/testdata/print_pdf_v1/README.md), [kontrola vzhledu](https://github.com/Liborias/PDF-Blacksmith/blob/e6f4e570d1c25b326cf699b192cb31cf31890e7a/testdata/print_pdf_v1/check_output.py) a [kontrola desek](https://github.com/Liborias/PDF-Blacksmith/blob/e6f4e570d1c25b326cf699b192cb31cf31890e7a/testdata/print_pdf_v1/check_plates.py).
- Navazuj na [engine.py](https://github.com/Liborias/PDF-Blacksmith/blob/bd3b9ec0ce6073aed9828b35c72b06c71f9e1421/engine.py), [proof.py](https://github.com/Liborias/PDF-Blacksmith/blob/bd3b9ec0ce6073aed9828b35c72b06c71f9e1421/proof.py), [export_print_stage.py](https://github.com/Liborias/PDF-Blacksmith/blob/bd3b9ec0ce6073aed9828b35c72b06c71f9e1421/export_print_stage.py) a [runtime_windows.go](https://github.com/Liborias/PDF-Blacksmith/blob/bd3b9ec0ce6073aed9828b35c72b06c71f9e1421/runtime_windows.go). Poslední soubor je společným místem budoucí integrace.

## Implementace a podmínky převzetí

1. Přidej jednoznačně rozlišený vstup pro plán v1. Navržené názvy jsou akce `print_pdf` a pole `print_plan` s objektem JSON. Případnou odchylku zdokumentuj pro UI. Vnější požadavek samostatně předává pracovní vstup, případné heslo, cíl a schválení export_sources a export_target. Heslo neukládej do plánu ani logu. Zachovej chování print_page a běžného exportu.
2. Ověř typy, limity, verzi, neprázdnost, pořadí a kapacitu listů, existenci stránek od jedné, CropBox, konečnost a konzistenci rozměrů, průniků a matic. Porovnej otisky se skutečně použitými bajty pracovní verze a případného ICC, ověř typ profilu, oprávnění a ochranu podpisů. Nevěř samotným cestám. Při chybě nepublikuj soubor.
3. Respektuj forms a notes samostatně podle pravidel proof.stage_print_content a příznaků Print. Zajisti vytištěný vzhled hodnot bez dvojího vykreslení. Nezaměňuj odkazy, widgety, podpisy a poznámky. Nepodporované případy včetně skrytí XFA bezpečně odmítni.
4. Vytvoř jeden list na položku sheets s rozměry paper_pt. Použij vektorové vložení izolované pro každou buňku. Ořízni v souřadnicích listu podle clip_pt a aplikuj matrix jednou na původní obsah. Matice již zahrnuje posun CropBoxu, UserUnit, obě rotace a měřítko. Nevyplňuj prázdné koncové buňky.
5. Převáděj sestavené listy. Mapuj conversion.mode na color_mode, účinné gray_profile, gray_custom_icc, k_profile a allow_raster do požadavku enginu, proof_dpi a repair_dpi do export_settings přes export. Zachovej platné výchozí hodnoty pro neaktivní pole. Ověř unchanged, gray, rich_black i k_cmyk. U unchanged se listy také skládají. Rastrovou opravu připusť jen při výslovném souhlasu v podporovaném režimu gray. Nikdy automaticky nerasterizuj celý list.
6. Využij ochrany guarded_export včetně opakované kontroly originálu, pracovní kopie a cíle. Zachovej progress, ověření výsledku a verify_k_output pro příslušné režimy. Před zveřejněním ověř čitelnost, počet a rozměry listů a příslušné barevné podmínky. Při chybě nebo zrušení ukliď dočasná data a ponech zdroj i dřívější cíl beze změny. Referenční kontroly níže patří do testů, jejich podmínky pro dva neprázdné listy nelze zobecnit na všechny dokumenty.

## Reprodukce bez sloučení větví

Pro referenci lze vedle pracovní kopie vytvořit oddělený worktree z ověřeného SHA. Příkazy předpokládají dostupný commit po fetch a volnou cestu. Použij připravené prostředí projektu s PyMuPDF, Pillow, pikepdf a Ghostscriptem v PATH. V PowerShellu z kořene větve Codexu spusť

```powershell
git fetch origin chatgpt/ui-review
git worktree add --detach ../blacksmith-reference-295 e6f4e570d1c25b326cf699b192cb31cf31890e7a
Set-Location ../blacksmith-reference-295
python testdata/print_pdf_v1/test_output.py -v
python testdata/print_pdf_v1/test_plates.py -v
```

V připraveném prostředí Go na Windows se závislostmi projektu lze zkontrolovat i kodér příkazem `go test -run '^TestPrintNUpPDFReferenceV1$' .`.

V pracovní kopii Codexu doplň integrační test, který předá oba vstupy ze složky reference skutečnému enginu a vytvoří čerstvý výsledek v samostatném testovacím adresáři. Zaznamenej přesný příkaz jeho spuštění. V kořeni referenční kopie nastav proměnnou na skutečnou cestu k tomuto výsledku a spusť obě kontroly nad stejným souborem.

```powershell
$result = Read-Host "Úplná cesta k výslednému PDF z C5"
python testdata/print_pdf_v1/check_output.py "$result"
if ($LASTEXITCODE -ne 0) { throw "Chyba vzhledu" }
python testdata/print_pdf_v1/check_plates.py "$result"
if ($LASTEXITCODE -ne 0) { throw "Chyba separací" }
Get-FileHash -Algorithm SHA256 testdata/print_pdf_v1/source.pdf
```

Očekávány dva listy A3 na šířku, stránky 1–4 a pak 5 vlevo nahoře, otočení 0/90/180/270/90°, bez pruhu mimo výřez. Trojúhelník pole zůstane, čtverec poznámky zmizí. Šedá Gamma 2.2, na obou listech jen kresba K při 150 dpi. Navíc ověř strukturu vektorového výstupu a skutečnou volbu profilu. Vizuální a separační testy samy tyto dvě vlastnosti neprokazují.

Přidej záporné testy neplatné verze, změněného zdroje, chybného ICC, neplatné matice, nepovoleného rastrování, změny cíle a zrušení. Spusť dosavadní regrese C5 a exportu. Při předání uveď SHA, změněné soubory, formát volání a odpovědi včetně chyb, výsledky testů, otisky před a po, omezení a kolize pro pozdější integraci. Odděl výsledky syntetických vzorků od skutečného průchodu enginem.

## Návrh potvrzení podpory pro UI · 295.16

Až bude C5 skutečně podporovat celý tiskový plán v1 včetně chráněného výstupu, potvrďte dohodnutý formát s UI. Návrh přidává do každé úspěšné odpovědi print_page volitelné pole view.print_plan_version jako celé číslo 1. Při neúplné implementaci pole vynechat. UI vyžaduje shodu všech obsazených buněk aktuálního listu. Toto potvrzení samo nezpřístupňuje ukládání ani nenahrazuje validaci vstupů a cíle.
