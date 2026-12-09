package main

import (
	"strings"
	"testing"

	"github.com/amken3d/Pingo/pindata"
)

func gpioPin(t *testing.T, spec pindata.BoardSpec, gpio int) pindata.Pin {
	t.Helper()
	for _, p := range pindata.GPIOPins(spec) {
		if p.GPIO == gpio {
			return p
		}
	}
	t.Fatalf("%s has no GPIO %d", spec.ShortName, gpio)
	return pindata.Pin{}
}

func TestQuickAssign(t *testing.T) {
	pico := pindata.GetSpec(pindata.Pico)
	pico2 := pindata.GetSpec(pindata.Pico2)
	esp32 := pindata.GetSpec(pindata.ESP32DevKitC)
	i2c0SDA := pindata.Function{Name: "I2C0 SDA", Category: "I2C"}

	tests := []struct {
		name     string
		spec     pindata.BoardSpec
		gpio     int
		cat      string
		sel      map[int]pindata.Function
		wantFn   string
		wantHint string // substring; "" means no hint
	}{
		{"one wired function", pico, 4, "I2C", nil, "I2C0 SDA", ""},
		{"RP2040 CTS pin", pico, 2, "UART", nil, "UART0 CTS", ""},
		{"nothing in category", pico, 4, "ADC", nil, "", ""},
		{"function already placed", pico, 4, "I2C", map[int]pindata.Function{0: i2c0SDA}, "", "already on GP0"},
		{"RP2350 CTS pin also has TX", pico2, 2, "UART", nil, "", "UART0 CTS, UART0 TX"},
		{"matrix only, input-only pin", esp32, 34, "UART", nil, "", "UART0 RX, UART1 RX, UART2 RX through the GPIO matrix"},
		{"matrix only", esp32, 4, "UART", nil, "", "any UART function through the GPIO matrix"},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			f, hint := quickAssign(tt.spec, gpioPin(t, tt.spec, tt.gpio), tt.cat, tt.sel)
			if f.Name != tt.wantFn {
				t.Errorf("function = %q, want %q", f.Name, tt.wantFn)
			}
			if (tt.wantHint == "") != (hint == "") || !strings.Contains(hint, tt.wantHint) {
				t.Errorf("hint = %q, want one containing %q", hint, tt.wantHint)
			}
		})
	}
}

// TestPinClickWithPeripheralOnly: picking a peripheral and clicking a
// highlighted pin assigns it, as the on-screen hint says.
func TestPinClickWithPeripheralOnly(t *testing.T) {
	switchBoard(0) // Pico
	t.Cleanup(func() { clearAllSelections(); activeFilter.Set("All"); pinHint.Set("") })
	spec := currentSpec()
	if spec.Board != pindata.Pico {
		t.Fatalf("board 0 is %s, want the Pico", spec.ShortName)
	}
	activeFilter.Set("SPI")
	selectedPeriphFunc.Set("")

	handlePinClick(gpioPin(t, spec, 2))
	if got := selections.Get()[2].Name; got != "SPI0 SCK" {
		t.Fatalf("GP2 = %q after click, want SPI0 SCK", got)
	}
	handlePinClick(gpioPin(t, spec, 18)) // SPI0 SCK again: already on GP2
	if _, ok := selections.Get()[18]; ok || !strings.Contains(pinHint.Get(), "already on GP2") {
		t.Fatalf("GP18 click: selections %v, hint %q", selections.Get(), pinHint.Get())
	}
	handlePinClick(gpioPin(t, spec, 2)) // clicking an assigned pin frees it
	if len(selections.Get()) != 0 || pinHint.Get() != "" {
		t.Fatalf("after freeing GP2: selections %v, hint %q", selections.Get(), pinHint.Get())
	}
}
