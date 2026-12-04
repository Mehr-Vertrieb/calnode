# Boardly Terminservice (Calnode-Fork)

**TL;DR:** Boardlys eigener Terminservice auf Basis des öffentlichen Calnode-Forks. Dieser Branch enthält ausschließlich den Boardly-Footer und passende feste Rechtstextseiten für die bestehende Instanz.

**Stand:** 2026-12-04

## Art und Zweck

- Eigenes Produkt: Terminbuchung für Boardly unter `https://termin.boardly.de`.
- Änderungen dieses Branches gelten ausschließlich für ein eigenes Boardly-Image, nicht für die anderen Calnode-Instanzen.

## Stand

- Produktivbasis vor dieser Änderung: `2a8878c`, Image `calnode:2a8878c`.
- Seit 04.12.2026 produktiv: aktuelles Boardly-Vektorlogo mit Schrift, Impressum und Datenschutz direkt unter der Buchungsbox, Sprachwahl erhalten, keine Calnode-Werbung oder zusätzliche Betreiberzeile. Auch der Widget-Footer enthält die zwei Rechtslinks.
- Aktiver Produktcode `2aeb9bc60ca904127f2984e372a814f8746cea10`, Image `calnode:boardly-footer-20261204-r2`, native Docker-/OCIindex-ID `sha256:5a08ea89cee532f5fa656e0e0eb44353f5b971990052b153e51be2ef6fc5887a`. Live-Browserprüfung und getrennte unabhängige Vollprüfungen der Vor-/Nachsicherung sind abgeschlossen; 13 Nachbarn und SQLite-/Volumebestand sind erhalten.
- Der erste Versuch wurde selektiv zurückgerollt. Der zweite wurde mit korrigierten strikten Betriebsvergleichen erfolgreich geliefert; sein erster unmittelbarer HTTP-Read traf 502, die nachgelagerte gezielte öffentliche und Browserprüfung war vollständig erfolgreich. Details: `docs/boardly-footer.md`.
- Fachlicher Fortschritt: `Boardly/docs/Roadmap-Kundenstart.md`; hier entsteht keine zweite Roadmap.

## Technik

- Go, eingebettetes SvelteKit-Adminfrontend, SQLite; unveränderte Kalender-/Mailanbindung.
- KVM4 `srv1187217`, Stack `/root/stacks/boardly-calnode`, Container `boardly-calnode`, Volume `boardly-calnode-data`.
- Bestehendes Caddy, Netze `boardly-edge` und `boardly-egress`; keine Routen- oder Netzänderung erforderlich.

## Zugänge

- Keeper „Calnode KVM4 (termin.boardly.de)“, „Calnode Admin (termin.boardly.de)“, „Boardly - Brevo SMTP“.

## Wo was liegt

- Fork: https://github.com/Mehr-Vertrieb/calnode, Branch `codex/boardly-footer`, genaue Basis `2a8878c`.
- Herkunft, Umfang und Aktualisierungsweg: `docs/boardly-footer.md`.

## Betrieb

- Build über vorhandenes Dockerfile; eigener Tag `calnode:boardly-footer-20261204-r2`.
- Gezielt geprüft: `go test ./internal/handler ./internal/server -run 'Test(BoardlyLegalPages|PublicPages_businessBranding|BookingSurfaces|EmbedJS)' -count=1`; im Serverpaket greift diese Auswahl nicht.
- Rollout nur nach serieller Hostkoordination und eigener aktueller SQLite-/Config-/Imagesicherung. Nur die Imagezeile der vorhandenen `.env` ändern und den einen Compose-Service erneuern.
- Rückweg: ursprüngliche `.env` und ursprüngliches Image, ohne Zurücksetzen der laufenden Termindatenbank.

## Offene Entscheidungen und Risiken

- Rechtstexte sind die vorhandenen selbst erstellten Boardly-Texte, keine anwaltlich geprüfte Fassung.
- Die laufende automatische Calnode-Sicherung ist ein eigener Betriebsumfang; die Release-Sicherung ersetzt sie nicht.

## Bezüge

- Marke und second-brain: `projekte/boardly/`.
- Weitere Repos: `Mehr-Vertrieb/Boardly-v2`, `Mehr-Vertrieb/boardly-website`.
