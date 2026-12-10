// Package binaryclock stellt Zahlen und Uhrzeiten mit Sternen dar.
package binaryclock

// Diese Aufgaben stellen Zahlen mit Sternen dar, zuerst im Unärsystem
// als Strichliste, dann im Binärsystem, und setzen daraus die Anzeige
// der Binäruhr zusammen.
// Die Funktionen erhalten die Uhrzeit als Parameter und lesen nicht selbst die Uhr.

// Unary erwartet eine Zahl `n` ab `0` und liefert ihre Darstellung
// im Unärsystem: eine Strichliste aus `n` Sternen,
// z. B. "*****" für `5` und "" für `0`.
func Unary(n int) string {
	// Hinweis:
	// Beginnen Sie mit einem leeren String und hängen Sie
	// in einer Schleife `n`-mal einen Stern an.

	stars := ""
	for i := 0; i < n; i++ {
		stars += "*"
	}
	return stars
}

// Binary erwartet eine Zahl `n` ab `0` und eine Anzahl von Stellen `width`,
// mit der sich `n` im Binärsystem darstellen lässt. Sie liefert die
// Binärdarstellung von `n` mit genau `width` Stellen, mit "*" für eine `1`
// und "." für eine `0`. Für `21` mit `6` Stellen ist das ".*.*.*",
// denn `21` ist binär `010101`.
func Binary(n, width int) string {
	// Hinweis:
	// Die letzte Stelle von `n` im Binärsystem ist der Rest der Division
	// durch `2`, also `n % 2`. Nach `n = n / 2` ist die vorletzte Stelle
	// die letzte. Die Stellen entstehen so von hinten nach vorne;
	// hängen Sie jede neue Stelle deshalb vorne an.

	digits := ""
	for i := 0; i < width; i++ {
		if n%2 == 1 {
			digits = "*" + digits
		} else {
			digits = "." + digits
		}
		n = n / 2
	}
	return digits
}

// Clock erwartet eine Uhrzeit aus Stunde, Minute und Sekunde und liefert
// die Anzeige der Binäruhr: drei Zeilen mit je sechs Stellen für Stunde,
// Minute und Sekunde, jede Zeile mit einem Zeilenumbruch "\n" am Ende.
// Um 21:34:36 Uhr ist das ".*.*.*\n*...*.\n*..*..\n".
func Clock(hour, minute, second int) string {
	// Hinweis:
	// Mit sechs Stellen lassen sich alle Zahlen von `0` bis `63` darstellen,
	// das reicht für Stunden, Minuten und Sekunden.

	return Binary(hour, 6) + "\n" + Binary(minute, 6) + "\n" + Binary(second, 6) + "\n"
}
