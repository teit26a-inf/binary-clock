package binaryclock

// Weiterführende Aufgaben: Viele echte Binäruhren zeigen jede Ziffer
// einzeln an. Außerdem soll sich die Anzeige wieder ablesen lassen.

// BCD erwartet eine Zahl `n` von `0` bis `99` und liefert ihre beiden
// Dezimalziffern einzeln im Binärsystem, jede mit vier Stellen und
// getrennt durch ein Leerzeichen. Für `21` ist das "..*. ...*",
// denn `2` ist binär `0010` und `1` ist `0001`.
// Die Abkürzung steht für "binary coded decimal".
//
// TODO
func BCD(n int) string {
	return ""
}

// Value erwartet eine Binärdarstellung aus "*" und "." wie von `Binary`
// und liefert die Zahl, die sie darstellt, z. B. `21` für ".*.*.*".
// Für einen leeren String liefert sie `0`.
//
// TODO
func Value(pattern string) int {
	return 0
}
