package binaryclock

// Weiterführende Aufgaben: Viele echte Binäruhren zeigen jede Ziffer
// einzeln an. Außerdem soll sich die Anzeige wieder ablesen lassen.

import "strings"

// BCD erwartet eine Zahl `n` von `0` bis `99` und liefert ihre beiden
// Dezimalziffern einzeln im Binärsystem, jede mit vier Stellen und
// getrennt durch ein Leerzeichen. Für `21` ist das "..*. ...*",
// denn `2` ist binär `0010` und `1` ist `0001`.
// Die Abkürzung steht für "binary coded decimal".
func BCD(n int) string {
	// Hinweis:
	// Die Zehnerziffer ist `n / 10`, die Einerziffer `n % 10`.
	// Für die Binärdarstellung gibt es schon eine Funktion.

	return Binary(n/10, 4) + " " + Binary(n%10, 4)
}

// Value erwartet eine Binärdarstellung aus "*" und "." wie von `Binary`
// und liefert die Zahl, die sie darstellt, z. B. `21` für ".*.*.*".
// Für einen leeren String liefert sie `0`.
func Value(pattern string) int {
	// Hinweis:
	// `strings.Split(pattern, "")` zerlegt den String in einzelne Zeichen.
	// Gehen Sie die Stellen von links nach rechts durch: Jede weitere
	// Stelle verdoppelt den bisherigen Wert, ein Stern zählt eins dazu.

	value := 0
	for _, digit := range strings.Split(pattern, "") {
		value = value * 2
		if digit == "*" {
			value = value + 1
		}
	}
	return value
}
