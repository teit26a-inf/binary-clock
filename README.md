# Binäruhr

Eine Binäruhr zeigt die aktuelle Uhrzeit mit Sternen an, je eine Zeile
für Stunden, Minuten und Sekunden. Jede Zahl steht dabei im Binärsystem
mit sechs Stellen, `*` für eine `1` und `.` für eine `0`.
Um 21:34:36 Uhr sieht das so aus:

```text
.*.*.*
*...*.
*..*..
```

In dieser Einheit entsteht eine kleine Bibliothek für diese Anzeige.
Außerdem gibt es ein Programm, das damit die aktuelle Uhrzeit anzeigt.

## Aufbau

- [`binaryclock`](binaryclock): die Bibliothek.
- [`cmd`](cmd): das Programm `clock`.

## Aufgaben

Für jede Funktion sind Name, Parameter und eine Beschreibung im Kommentar
vorgegeben, die erwarteten Ergebnisse stehen in den Tests.
Zu schreiben ist jeweils der Rumpf der Funktion.
Empfohlene Reihenfolge:

1. [`binaryclock/stars.go`](binaryclock/stars.go): `Unary`, `Binary` und `Clock`,
   eine Zahl im Unärsystem als Strichliste, dann im Binärsystem,
   und daraus die Anzeige der Uhr.
2. [`cmd/clock/main.go`](cmd/clock/main.go): `main`, das Programm, das die
   aktuelle Uhrzeit anzeigt. Für `main` gibt es keinen Test, weil es die Uhr liest.
3. Weiterführend: `BCD` und `Value` in [`binaryclock/digits.go`](binaryclock/digits.go),
   jede Ziffer einzeln im Binärsystem und das Ablesen einer Anzeige.

Die Tests späterer Aufgaben schlagen fehl, bis diese gelöst sind.
Einzelne Tests lassen sich gezielt ausführen,
z. B. mit `go test ./binaryclock -run ExampleBinary`.

## Hinweise

- Die Funktionen der Bibliothek erhalten die Uhrzeit als Parameter und lassen
  sich deshalb mit festen Uhrzeiten testen. Nur das Programm liest mit
  `time.Now()` die Uhr.

## Ausführen

Im Verzeichnis dieser Einheit (dort, wo die Datei `go.mod` liegt):

- `go test ./...`: führt alle Tests aus.
- `go run ./cmd/clock`: zeigt die aktuelle Uhrzeit an.
