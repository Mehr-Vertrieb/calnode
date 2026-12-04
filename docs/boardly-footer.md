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
