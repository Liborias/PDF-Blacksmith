# Společná integrace vodítek a úprav výběru C2.1–C2.3

## Zdrojové revize

- ChatGPT `9f0602f5b3531977f201468ddd56f4a665c5af30`. Zahrnuje pravítka, vodítka, skupiny, barvy, kontextový panel a globální zámek a viditelnost. Ověřená revize CI `0e6a0b2e496aeecb157d5ec8a2707ce4041bd12b` má stejný produktový kód. Rozdíl proti pozdějšímu HEAD ChatGPT `a466f48` obsahoval pouze předávací dokumentaci. [CI vodítek](https://github.com/Liborias/PDF-Blacksmith/actions/runs/47134107105)
- Codex `5bfa563a42ec6340253be85bccd13ce04aa69464`. Zahrnuje pracovní vrstvy, typografii C1 a přesun, proporcionální změnu velikosti a otáčení smíšeného výběru C2.1–C2.3.
- Společný předek `d01753be63e0bed719245b559d0376f8b62731d8`. Obnovitelný výchozí stav integrační větve je první rodič sloučení `9f0602f`, lokálně zachycený i pod `refs/backup/pdf-blacksmith/integration-9f0602f`.
- Merge commit `0399b7af854d0af87251a913c2cbe9fb199f772c` se dvěma výše uvedenými rodiči na větvi `integration/exe-guides-c1-c2-1`. [PR #3](https://github.com/Liborias/PDF-Blacksmith/pull/3)

## Rozřešení překryvů

- V aktualizaci pracovní revize se obnovují geometrie a vodítka i remapované pracovní vrstvy. Překreslení lokálního výřezu znovu invaliduje vrstvu vodítek na celé viditelné stránce. Dlaždice mimo obrazovku nezdržuje vykreslení vodítka.
- Jazykové katalogy ve formátech CSV a JSON obsahují shodných 1 249 unikátních klíčů a zachovávají existující testy. Dříve plánovaná typografická funkce už má vlastní hotové ovladače, takže její neaktuální hláška zůstala odstraněná.
- Vodítka i pracovní vrstvy sdílejí jedinou registraci schválené ikony odemčení. Atlas nadále obsahuje samostatné ikony pravítka a koše vodítek.
- Platí obě ověřené aktivace testovacího ovládání vodítek. Rozpracované formuláře F1 jsou pozastavené.

## Ověření

- `go test ./... -count=1` na Linuxu. Testovací běh pro Windows x64 zkompilovaný s `GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go test -c` a spuštěný ve Wine. Prošel nový regresní test zobrazených a odložených dlaždic.
- Ve Wine ověřeny přesun, změna velikosti, otáčení a opětovná editace otočeného textu. Ve společném okně ověřena tvorba vodítka z pravítka, jeho zachování po otočení, po Zpět i po Znovu a nepřítomnost vodítka v PDF, náhledu tisku a náhledu separací.
- Kontroly PDF pro text, objekty, vrstvy, záložky, geometrii, sloučení a vložení stran. Pixelové kontroly tištěného a šifrovaného PDF. Pracovní skrytí nemění separační ani tiskový rastr a kopie zachovává bajty originálu.
- Všech 107 exportních testů prošly s přibaleným Ghostscriptem 10.08.0 a pikepdf 10.18.2 ve Wine. S přibaleným Ghostscriptem prošel i OCR test skenu, vektorového a otočeného textu. Systémový Ghostscript v Linuxu neposkytuje OCR zařízení `pdfocr8`.
- Přímá kontrola ve Windows a ruční kontrola různých nastavení DPI zůstávají otevřené. Při zveřejnění zdrojové integrace se sestavení pracovního EXE nespustilo. Před společným sestavením byly čítače na 3 dokončených implementačních krocích za Codex a 13 za ChatGPT od jejich předchozích ověřených sestavení.

Po zveřejnění větve GitHub oznámil stav PR #3 jako sloučený s merge commitem `0399b7a`. Seznam běhů Actions pro integrační větev byl při kontrole prázdný.

[Koordinační postup](https://github.com/Liborias/PDF-Blacksmith/blob/chatgpt/ui-review/docs/pracovni/chatgpt/BUILD_COORDINATION.md)

## Pracovní sestavení Windows x64 · 4. prosince 2026

Schválené sestavení vychází ze sloučení `0399b7af854d0af87251a913c2cbe9fb199f772c` a sestavovací revize `51f4b48da92b535bcb4b57ee7d8fb55fc6afb8f2`. Při přípravě sestavení byly špičky větví ChatGPT `a466f48e383bfeeaede4918e76259faeaa373ae5` a Codex `5bfa563a42ec6340253be85bccd13ce04aa69464`. Produktový kód ChatGPT odpovídá ověřenému rodiči sloučení `9f0602f`. Následující revize ChatGPT `5484bf34b117ce099703f9b4f10a129d2849cfe2` vznikla po sestavení a doplnila předání. Obnovitelný bod před přípravou sestavení je `9b5cccaf79eb2181fe13db948e0d2406cd3a89a5`. [GitHub Actions](https://github.com/Liborias/PDF-Blacksmith/actions/runs/47395686805)

ZIP obsahuje `PDFBlacksmith-review-51f4b48da92b.exe`, `BUILD_INFO.txt`, `SHA256SUMS.txt` a licenci ikon Lucide. GitHub uvádí 77 054 035 bajtů a dostupnost do 3. ledna 2027 v 19:16 SEČ. [Stažení ZIP](https://github.com/Liborias/PDF-Blacksmith/actions/runs/47395686805/artifacts/15872673837)

- SHA-256 EXE je `15e53da824a4600314aa6175cbef3be19ead18209fd827345d2b7ac1752bc5f6`.
- SHA-256 ZIP je `fc6f8bc099e9743a70b36bb18c2f19cb33ed2c767b08b7f70798df13f527c985`.

GitHub Actions úspěšně dokončil Go testy a sestavení Windows x64. Stažený archiv prošel kontrolou obou součtů, souboru `BUILD_INFO.txt` a formátu EXE pro Windows x64. Ve Wine stažené EXE vytvořilo vodítko z pravítka, otočilo text a vektorovou kresbu a zachovalo vodítko po Zpět i Znovu. Vodítko se ve výsledném PDF, v náhledu tisku ani v náhledu separací neprojevilo. S přibaleným Ghostscriptem 10.08.0 a pikepdf 10.18.2 prošlo 107 exportních testů a kontrola OCR skenu, vektorového a otočeného textu se zachováním vzhledu a stávajícího textu. Přímá kontrola ve Windows a ruční kontrola DPI zůstávají otevřené.

Toto je výchozí bod dalšího počítání implementačních kroků pro společné sestavení.
