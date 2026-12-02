# Pomůcky rozvržení — inventura 248

Zdrojový stav: 6644a6a8f4b0d7704ad6f1f3810ab500a6e02817. HTML/specifikace nejsou důkaz implementace.

| Funkce | Nativní stav | Další krok |
|---|---|---|
| Mřížka | layout_aids_windows.go, layout_grid.go: per-tab viditelnost, hlavní 5 mm, jemné 1 mm při dostatečném zoomu, adaptivní rozestupy, pracovní overlay | Nápověda v 248; GUI ověřit |
| Pravítka | Ve zkontrolovaném nativním panelu nejsou samostatné ovladače ani implementace pravítek | Připravit geometrický model a UI |
| Vodítka | Atlas obsahuje viditelnost/zámek; skutečné ovládání vodítek v nativním panelu chybí | Model a interakce zvlášť |
| Přichytávání | HTML model není nativní SnapEngine; mřížka je vizuální pomůcka | UI/model připravit před C4, bez falešné aktivace |

Nezasahovat do PDF, nepřidávat mrtvé ovladače, neoznačovat prototyp za funkční. Schválené zadání MASTER a C4 zachováno.
