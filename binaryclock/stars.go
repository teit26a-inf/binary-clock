// Package binaryclock stellt Zahlen und Uhrzeiten mit Sternen dar.
package binaryclock

// Diese Aufgaben stellen Zahlen mit Sternen dar, zuerst im Unärsystem
// als Strichliste, dann im Binärsystem, und setzen daraus die Anzeige
// der Binäruhr zusammen.
// Die Funktionen erhalten die Uhrzeit als Parameter und lesen nicht selbst die Uhr.

// Unary erwartet eine Zahl `n` ab `0` und liefert ihre Darstellung
// im Unärsystem: eine Strichliste aus `n` Sternen,
// z. B. "*****" für `5` und "" für `0`.
//
// TODO
func Unary(n int) string {
	return ""
}

// Binary erwartet eine Zahl `n` ab `0` und eine Anzahl von Stellen `width`,
// mit der sich `n` im Binärsystem darstellen lässt. Sie liefert die
// Binärdarstellung von `n` mit genau `width` Stellen, mit "*" für eine `1`
// und "." für eine `0`. Für `21` mit `6` Stellen ist das ".*.*.*",
// denn `21` ist binär `010101`.
//
// TODO
func Binary(n, width int) string {
	return ""
}

// Clock erwartet eine Uhrzeit aus Stunde, Minute und Sekunde und liefert
// die Anzeige der Binäruhr: drei Zeilen mit je sechs Stellen für Stunde,
// Minute und Sekunde, jede Zeile mit einem Zeilenumbruch "\n" am Ende.
// Um 21:34:36 Uhr ist das ".*.*.*\n*...*.\n*..*..\n".
//
// TODO
func Clock(hour, minute, second int) string {
	return ""
}
