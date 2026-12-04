# Boardly Terminservice (Calnode-Fork)

**TL;DR:** Boardlys eigener Terminservice auf Basis des öffentlichen Calnode-Forks. Dieser Branch enthält ausschließlich den Boardly-Footer und passende feste Rechtstextseiten für die bestehende Instanz.

**Stand:** 2026-12-04

## Art und Zweck

- Eigenes Produkt: Terminbuchung für Boardly unter `https://termin.boardly.de`.
- Änderungen dieses Branches gelten ausschließlich für ein eigenes Boardly-Image, nicht für die anderen Calnode-Instanzen.

## Stand

- Produktivbasis vor dieser Änderung: `2a8878c`, Image `calnode:2a8878c`.
- Boardly-Footer, Widget-Footer und `/impressum` sowie `/datenschutz` sind lokal gebaut und gezielt geprüft; tatsächlicher Releasebeleg wird im Boardly-Produktrepo geführt.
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

- Build über vorhandenes Dockerfile; eigener Tag `calnode:boardly-footer-20261204`.
- Gezielt geprüft: `go test ./internal/handler ./internal/server -run 'Test(BoardlyLegalPages|PublicPages_businessBranding|BookingSurfaces|EmbedJS)' -count=1`; im Serverpaket greift diese Auswahl nicht.
- Rollout nur nach serieller Hostkoordination und eigener aktueller SQLite-/Config-/Imagesicherung. Nur die Imagezeile der vorhandenen `.env` ändern und den einen Compose-Service erneuern.
- Rückweg: ursprüngliche `.env` und ursprüngliches Image, ohne Zurücksetzen der laufenden Termindatenbank.

## Offene Entscheidungen und Risiken

- Rechtstexte sind die vorhandenen selbst erstellten Boardly-Texte, keine anwaltlich geprüfte Fassung.
- Die laufende automatische Calnode-Sicherung ist ein eigener Betriebsumfang; die Release-Sicherung ersetzt sie nicht.

## Bezüge

- Marke und second-brain: `projekte/boardly/`.
- Weitere Repos: `Mehr-Vertrieb/Boardly-v2`, `Mehr-Vertrieb/boardly-website`.
