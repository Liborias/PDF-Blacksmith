# Tisk do PDF · referenční případ v1

Vstup source.pdf se předává odděleně od request.json. Zachovat přesné bajty včetně LF kvůli SHA-256. Test v kořeni projektu spustit v připraveném prostředí Go příkazem `go test -run '^TestPrintNUpPDFReferenceV1$' .`. Test sestaví plán a porovná JSON ze skutečného kodéru s referencí po odstranění formátovacích mezer.

## Očekávaný výsledek pro C5

Dva listy A3 na šířku, 420 × 297 mm, počátek vlevo dole, bez okrajů a mezer. Každá buňka má 210 × 148,5 mm. Přizpůsobit na střed bez deformace. V PDF použít body podle paper_pt. Pro kontrolu hranic a středů po zápisu tolerovat 0,01 bodu.

| List | Buňka | Číslo | Otočení po směru hodin | Roh se značkou po převodu |
|---|---|---|---|---|
| 1 | vlevo nahoře | 1 | 0° | levý horní |
| 1 | vpravo nahoře | 2 | 90° | pravý horní |
| 1 | vlevo dole | 3 | 180° | pravý dolní |
| 1 | vpravo dole | 4 | 270° | levý dolní |
| 2 | vlevo nahoře | 5 | 90° | pravý horní |

Zbývající tři buňky druhého listu jsou prázdné. Rohy se vztahují k umístěnému výřezu. CropBox [10, 20, 410, 620] má 400 × 600 bodů. Úzký pruh vlevo mimo CropBox musí zmizet. První čtyři otočení jsou v PDF, páté existuje jen v pracovní verzi. Oříznout v clip_pt a použít matrix jednou na původní souřadnice.

Na stránce 1 zachovat vytištěný vzhled zaškrtnutého pole (černý trojúhelník), potlačit poznámku (černý čtverec vlevo od něj). Červené rohové značky převést do šedi Gamma 2.2. Při kontrole 150 dpi mají být C, M, Y a případné přímé desky prázdné. Rastrová oprava není povolena. Zdroj musí zůstat beze změny. Tato očekávání pro výsledné PDF se ověří až po zapojení C5.
