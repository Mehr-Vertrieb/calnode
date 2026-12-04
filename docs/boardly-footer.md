# Boardly-Footer auf der bestehenden Termininstanz

Änderung vom 04.12.2026 auf Basis `2a8878c` des Forks `Mehr-Vertrieb/calnode`. Dieser Boardly-Branch wird als separates Image gebaut. Andere Calnode-Instanzen erhalten dieses Image nicht automatisch.

Der gemeinsame `legalFooter` in `internal/handler/templates/_shared.html` gilt für Buchungs-, Verwaltungs-, Personen- und Teamseiten. Das eingebettete Widget hat seinen eigenen Footer in `internal/handler/embed.js`. Nach direkter Nutzerkorrektur enthalten beide an der bisherigen Stelle unmittelbar unter der Buchungsbox nur Impressum und Datenschutz; die zusätzliche Boardly-/Betreiberzeile entfällt. Sprachwahl und vorhandene Cookie-Einstellungen bleiben erhalten. Die Links führen bewusst auf die stabilen Rechtstextseiten der Termininstanz: Die entsprechenden Pfade auf der heutigen Hauptwebsite lieferten beim Check HTTP 404; V2s `/impressum` ist nur eine SPA-Antwort und V2s Datenschutzerklärung beschreibt die Anwendung.

## Rechtstextquelle und begrenzte Anpassung

Quelle ist `Mehr-Vertrieb/boardly-website`, Commit `5a8afe6fa2ea894bc6ae743f60844df9e4022b58`, `src/content/recht.tsx`, Stand Dezember 2026. PLAN O5 markiert diese selbst erstellten Texte seit 03.12.2026 als fertig; die zugehörigen Betreiberentscheidungen stehen im second-brain unter `eingang/2026-12-03-boardly-rechtstexte.md`. PLAN O21 belegt die vorhandene Kalenderverbindung und Brevo-SMTP dieser Instanz. Es wird keine anwaltliche Prüfung behauptet.

- Impressum: vorhandene Abschnitte vollständig übernommen.
- Datenschutz: vorhandene Abschnitte Verantwortlicher, Geltungsbereich, Hosting/Server-Logfiles, Erstgespräch/Terminbuchung einschließlich Google-Kalender und Brevo, Kontakt, Rechte sowie Bereitstellung/automatisierte Entscheidungen.
- Einzige inhaltliche Anpassung ist der Geltungsbereich auf `termin.boardly.de`; Nummerierung und schlichte Darstellung sind angepasst. Website-Analytics, Marketing, Maps und das Website-Einwilligungsbanner werden nicht für diesen Terminservice behauptet.
- Beide Seiten enthalten keine Tracking-Skripte oder externen Schriftressourcen und werden direkt vom vorhandenen Go-Server ausgeliefert. Die vorhandene Datenbankkonfiguration wird dafür nicht geändert.

Die statischen HTML-Dateien sind unter `internal/handler/templates/boardly/` eingecheckt. Bei einer Änderung der rechtlichen Ausgangstexte müssen diese beiden gezielt mitgezogen werden. Die Seiten gehören in dasselbe Image wie der Footer, damit kein Link zunächst auf 404 zeigt.

## Lizenz und Marke

Die auf der Basis enthaltene Apache-2.0-Lizenz gestattet Änderungen. `TRADEMARK.md` verlangt eine eigenständige Bezeichnung für modifizierte Angebote und untersagt den Eindruck einer offiziellen Calnode-Ausgabe. In den geprüften Dateien gibt es keine Pflicht, den öffentlichen Calnode-Werbelink zu erhalten; auf dieser Basis ist keine `NOTICE`-Datei enthalten. Bestehende Lizenz-/Copyrighttexte bleiben erhalten, geänderte Dateien tragen Änderungshinweise. `LICENSE` und `TRADEMARK.md` werden zusätzlich unter `/licenses/calnode/` ins Runtimeimage kopiert.

## Prüfung und Auslieferung

Ausgangsstand und geänderter Stand wurden mit vorhandenen Branding-/BookingSurfaces-/Embedtests geprüft; hinzu kommt der konkrete Test für vollständige Legalantworten, Antwortheader, fehlende Werbe-/Trackingskripte und unbekannte Pfade. `node --check internal/handler/embed.js`, Dockerbuild und tatsächliche lokale HTTP-/Ego-Prüfung mit leerer synthetischer Datenbank sind durchgeführt. Keine produktive Testperson, Buchung oder Kalender-/Mailaktion.

Der Runtimebuild verwendet weiterhin das vorhandene Dockerfile und denselben Basiscommit. Nur die bestehende Boardly-Compose-Imageauswahl wird umgestellt. Aktuelles SQLite einschließlich konsistenter Onlinekopie, sämtliche anderen Volumebytes, Stackkonfiguration und Originalimage werden vor Wirkung verschlüsselt gesichert, getrennt kopiert und unabhängig vollständig gelesen; danach neue Nachsicherung mit einem anderen Leser. Alte Images und Rückfallkonfiguration bleiben erhalten. Der normale Rückweg wechselt ausschließlich das Image zurück und spielt keine alte Datenbank über neue Termine.

Der tatsächliche produktive Vollzug und seine Grenzen werden im bestehenden Boardly-Produktrepo dokumentiert. Ein Git-Push allein beweist keinen Rollout.

## Direkte Nutzerkorrektur: aktuelles Logo

Maßgeblich ist der vom Nutzer verlinkte Vakanzkostenrechner unter `http://localhost:3001/vakanzkostenrechner`: `boardly-website/public/boardly-mark.svg` plus Schriftzug in Hanken Grotesk 800, 23px, -.03em, #16202a. Der Export enthält echte Vektorpfade einschließlich der Schrift, benötigt keine externe Schrift und ersetzt für das konfigurierte Unternehmen Boardly den unscharfen Kopf-PNG. Keine KI-Neugestaltung. Die alten violetten Boardly-PNGs aus dem Produktrepo wurden ausdrücklich verworfen. Logo und quadratische Bildmarke liegen zusätzlich als SVG/PNG auf dem Desktop.

## Tatsächliche Veröffentlichung am 04.12.2026

Produktstand `2aeb9bc60ca904127f2984e372a814f8746cea10` ist als `calnode:boardly-footer-20261204-r2` aktiv. Native Docker-/OCIindex-ID `5a08ea89cee532f5fa656e0e0eb44353f5b971990052b153e51be2ef6fc5887a`, amd64-Manifest `2d0d48058067e526793cec78f01d1c3e74c3b1f584cf19ded8e5c26b141080ed`, OCI-Konfigurationsdigest `0e5eeefdda4b80abcc57096e8f1637b8a09a535564a5d93d1a1f9fd3c73aba5b`. Diese verschiedenen Identitäten werden ausdrücklich getrennt geführt. Das tatsächlich übertragene Archiv hat SHA256 `ae0ca549f569712c06fbfbf9b7de467c8be4f8409f94858ae5e40acd47ca7f9a`.

Der Root-koordinierte selektive Wechsel betraf ausschließlich das bestehende Boardly-Calnode-Image. PRE 11:29:00.344993–11:29:15.901006 UTC und POST 11:31:30.626631–11:31:45.560230 UTC enthalten jeweils vollständige konsistente SQLite plus andere Volumebytes, Stackkonfiguration und jeweiliges Image. Drei lokale Ciphertexte und ihre drei getrennten tatsächlichen H4-Kopien wurden je Phase von unterschiedlichen unabhängigen Readerrollen vollständig bis EOF gelesen. PRE-Reader NativeExit 0/Finish 11:30:12.732789 UTC, POST-Reader NativeExit 0/Finish 11:32:56.890466 UTC, beide vor derselben unveränderten ursprünglichen PRE-START+900-Frist 11:44:00.344993 UTC.

Der korrigierte Vergleich bestätigt alle 13 echten Nachbarcontainer einschließlich vollständiger Konfiguration/Status/Mountmultimengen, denselben vollen logischen SQLite-Bestand und alle anderen Volumebytes. Compose und Secretsdatei blieben bytegleich. Die Umgebungsschlüssel und sämtliche Werte sind nativ exakt gleich; die Listenreihenfolge ist verschieden. Deshalb verwirft der Betriebsvergleich doppelte Schlüssel und vergleicht alle Werte strikt als Map. Für Nachbarn werden volle IDs, tatsächlich ausgeschlossener eigener Container, Root-RestartCount und vollständige kanonische Mountmultimengen verwendet.

Der eine R2-Installer endete mit Exit 0. Der unmittelbar erste öffentliche GET nach dem Start traf 502; das äußere Kontrollprogramm endete deshalb mit Exit 1 und führte seinen obligatorischen POST-Weg trotzdem vollständig aus. Es gab keine zweite Aktivierung. Die anschließende gezielte Nachlese lieferte Health, exakte Version, Buchungsseite, Impressum, Datenschutz und SVG jeweils mit HTTP 200. Der echte Ego-Browserpfad zeigte das vollständige SVG-Logo, genau Impressum/Datenschutz unterhalb und außerhalb der Buchungsbox, erhaltene Sprachwahl, mobile Ansicht ohne horizontales Scrollen sowie beide richtigen Rechtstextseiten nach echtem Klick. Keine Buchung oder produktive Testperson, kein Caddy-/Nachbar-/Kalender-/Mail-/Datenbankumbau. Host- und Browserleases sind zurückgegeben.

Der erste Versuch bleibt getrennt dokumentiert: falscher Vergleich von Image-ID und OCI-Konfigurationsdigest vor Wirkung gestoppt, anschließend einmaliger Env-Listenvergleich mit positivem Image-/Env-Rollback und eigenem unabhängig geprüftem POST. Seine alte Nachbar-Sammelhashprüfung schloss aufgrund eines Short-/Full-ID-Fehlers den eigenen Container nicht aus und wird nicht als vollständiger Nachbarerhalt-PASS ausgegeben. Die neue echte 13er-PRE-Baseline und ihr POST sind ein eigener Scope, keine Umbenennung der alten Belege.

Private Operatorbelege liegen beim vorhandenen Arbeitsnachweis `~/.dev-prozess/Boardly/calnode-footer-2026-12-04-r2/` (Rootslot, exakte Quellenpins, native Aktivierung, PRE/POST, unabhängige EOF-Atteste, öffentliche Nachlese und Screenshots). Der H4-Rückweg bleibt der bestehende selektive Image-/Envwechsel auf das erhaltene Originalimage, ausdrücklich ohne Rücksetzen neuer Termindaten. Die Release-Sicherungen ersetzen keine separate laufende automatische Calnode-Sicherung.
