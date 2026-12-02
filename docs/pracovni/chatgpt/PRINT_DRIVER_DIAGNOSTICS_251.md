# Diagnostika tiskových voleb 251

Zdroj: [DeviceCapabilitiesW](https://learn.microsoft.com/en-us/windows/win32/api/wingdi/nf-wingdi-devicecapabilitiesw), DC_COLORDEVICE/DC_DUPLEX: 1 potvrzuje schopnost, 0 nepodporováno, -1 nerozlišuje nepodporováno/chybu. DC_FIELDS označuje veřejné podporované členy DEVMODE, nikoli aktuálně nastavené dmFields. DC_ENUMRESOLUTIONS vrací skutečný seznam dvojic DPI. Přítomnost volby neznamená, že ji ovladač přijme v každé kombinaci.

- Zachovat původní raw výsledky, oddělit nedostupné pole, nepotvrzenou schopnost a fixní hodnotu. N-up a pending kopie zůstávají dočasné blokace v této etapě.
- Nikdy nevytvářet vymyšlené DPI. Pokud seznam chybí, zobrazit aktuální DC DPI jako neaktivní readout, nikoli jako volitelný kandidát. Jediná potvrzená aktuální dvojice je fixní; jiná/nepotvrzená kandidátní dvojice může být aplikována jen po normalizaci.
- UI diagnostika obsahuje pouze čísla DC_COLORDEVICE/DC_DUPLEX/DC_FIELDS/DC_ENUMRESOLUTIONS; žádná private data DEVMODE, cesty nebo automatický upload. Při hlášení chyby je užitečný název vybrané tiskárny a screenshot statusu; virtuální tiskárna nemá nutně fyzické schopnosti.
- Ověření skutečného ovladače musí provést uživatel na Windows. Nesimulovat duplex/color ani násilně zapisovat nepotvrzené pole. Při odmítnutí DocumentProperties nebo vytvoření DC zachovat původní relaci.
