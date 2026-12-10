package main

// Dieses Programm zeigt die aktuelle Uhrzeit als Binäruhr an.
// Es ist das einzige Stück Code in dieser Einheit, das die Uhr liest.

import (
	"fmt"
	"time"

	"binary-clock/binaryclock"
)

// main liest die aktuelle Uhrzeit und gibt sie zuerst zur Kontrolle
// als Text aus, z. B. "21:34:36", und darunter als Binäruhr.
func main() {
	// Hinweis:
	// `now := time.Now()` liefert den aktuellen Zeitpunkt. Mit `now.Hour()`,
	// `now.Minute()` und `now.Second()` werden daraus Stunde, Minute
	// und Sekunde abgefragt. Mit `%02d` gibt `fmt.Printf` eine Zahl
	// zweistellig aus, bei Bedarf mit einer Null davor.

	now := time.Now()
	fmt.Printf("%02d:%02d:%02d\n", now.Hour(), now.Minute(), now.Second())
	fmt.Print(binaryclock.Clock(now.Hour(), now.Minute(), now.Second()))
}
