package main

import "testing"

func TestParseSuggestionsStripsAnnotations(t *testing.T) {
	// Models often copy the system prompt's examples, including the
	// "(Raspberry Pi)" board note, or add markdown around the function.
	text := "PIN: GP4 -> I2C0 SDA       (Raspberry Pi Pico)\n" +
		"PIN: GP5 -> **I2C0 SCL**\n" +
		"PIN: GPIO18 -> `SPI3 SCK`  (ESP32)\n" +
		"PIN: pin 11 -> SPI MOSI.\n"
	want := []pinSuggestion{
		{GPIO: 4, Function: "I2C0 SDA"},
		{GPIO: 5, Function: "I2C0 SCL"},
		{GPIO: 18, Function: "SPI3 SCK"},
		{GPIO: 11, Function: "SPI MOSI"},
	}
	got := parseSuggestions(text)
	if len(got) != len(want) {
		t.Fatalf("got %d suggestions %+v, want %d", len(got), got, len(want))
	}
	for i := range want {
		if got[i] != want[i] {
			t.Errorf("suggestion %d = %+v, want %+v", i, got[i], want[i])
		}
	}
}
