# Závěrečný audit tiskového bloku – 260

Audit zdroje 75fa39d1363d; automatické CI 247–259 úspěšné. Tato revize je kandidát na review EXE po zeleném CI, nikoli potvrzení praktické funkčnosti.

| Oblast | Kontrola kódu / očekávání |
|---|---|
| 250–251 | Duplex label, skutečné DC_FIELDS/DC_COLORDEVICE/DC_DUPLEX/rozlišení; ztlumení neaktivních ikon, důvod, žádná vymyšlená DPI. |
| 252 | Jeden editovatelný combo preset/ruční zadání, desetinná čárka a šipky, custom-only row. |
| 253–257 | Kandidátní DC a plný plán před swap, fresh capabilities, strict roundtrip/PrintTicket=1, stale guard; kopie/řazení driver-managed, modal Cancel nezmění relaci. |
| 258–259 | Gaps X/Y v mm, linked/reset, společné cell bounds, zohlednění DPI, nula v one-up, zachování potvrzené hodnoty při range/grid/driver změnách; invalid draft blokuje tisk. |
| 260 | Ruční N=1 i automatická volba scale ponechá exact ověřený one-up mode (ne starý baseline s případným driver N-up). Dříve vázaný proof platí i při N=1, kontrola před StartDoc. Legacy one-up beze změny. Invalid range/gap umožní ruční návrat 1; validní rozsah musí být znovu spočten. Copy draft se nesmí začít při neplatné mezeře. |

## Manuální Windows akceptační scénář po novém EXE

Použít nejprve bezpečnou testovací kopii PDF o 5 nebo 13 očíslovaných stranách (různé orientace, text, barevné plochy). Tisk do nového PDF, pokud driver podporu N-up prokáže; jinak fyzická tiskárna a zaznamenat důvod. Výstup nesmí být vstup. Zkontrolovat název tiskárny a screenshot diagnostických statusů.

1. Světlý/tmavý motiv, CZ/EN, zoom 100/125/150 % Windows; scroll, tab, popisky a tooltipy. Barevnost/duplex/fixní DPI: aktivní vs dostupné vs nedostupné, žádná mrtvá barevná ikona. Ověřit volby proti nativním vlastnostem.
2. Vlastní scale 70,7 a 141,4 z jedné nabídky, přepsat 97,25, šipky, invalid 0/1001, návrat fit/100 %. Neplatná hodnota blokuje tisk.
3. N=2/4/6/9/16, obě orientace; 5 stran při N=2 → 3 tiskové strany, N=4 → 2, N=6 → 1. Rozsah/parita před seskupením, částečná poslední strana nezmění grid. Změny papíru/orientace/barvy/duplex/DPI/kopií a řazení podle schopností, žádné dvojité N-up. Při odmítnutí zachovat původní stav; Vlastnosti Cancel/OK a konflikt driver N-up.
4. X=4 Y=7,5 mm, linked on/off, reset; zkontrolovat mezery na náhledu/výstupu (skutečná mezera mezi obsahem může být větší než mezi buňkami kvůli fit). Změna orientace a formátu zachová mm, nevyhovující rozložení odmítnout; invalid draft zablokuje tisk; N=1 dovolí návrat/reset.
5. Kopie 2, collation podle driveru, potvrdit/vrátit draft; neplatná mezera nesmí vytvořit vzájemně blokované drafty. 100 %/Vlastní i ruční 1: jeden PDF list na tiskovou stranu, potvrzené nastavení a poslední scale, žádné driver-side seskupení. Návrat N>1 obnoví zapamatované mezery.
6. Zrušit během pending, změnit rozsah/tiskárnu/stranu; starý výsledek se nesmí publikovat. Zdroj změněn nebo výstup koliduje: odmítnutí před tiskem. Porovnat skutečný výtisk, počet stran a kopie. N-up aplikace striktně odmítne neprokazatelný driver; to není potvrzení nefunkčnosti ovladače ani hardwaru.

Knihařské funkce a vendor eko oddělené etapy. Neprovádět release/merge, neodstraňovat bezpečnostní guard kvůli kompatibilitě bez důkazu. Praktické testy Windows ani fyzický tisk CI neprovádí. 
