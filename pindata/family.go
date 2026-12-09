package pindata

import "fmt"

// Family groups boards whose chips share pin-muxing rules, naming and
// tooling. The UI asks the family — not the individual board — how to
// name a GPIO, which peripheral categories exist, and what advice the
// AI assistant should follow.
type Family int

const (
	FamilyRP     Family = iota // Raspberry Pi RP2040 / RP2350
	FamilyTeensy               // PJRC Teensy (NXP i.MX RT)
	FamilyESP32                // Espressif ESP32, -S3, -C3, -C6
)

// FamilyInfo describes what is common to every board in a family.
type FamilyInfo struct {
	Name string

	// GPIOPrefix is prepended to a GPIO number to form its name:
	// "GP" → GP4 (RP), "GPIO" → GPIO4 (ESP32), "pin " → pin 4 (Teensy,
	// whose numbers are Arduino pin numbers rather than port bits).
	GPIOPrefix string

	// AIRules is the family-specific section of the assistant's system
	// prompt.
	AIRules string
}

var families = map[Family]FamilyInfo{
	FamilyRP: {
		Name:       "Raspberry Pi RP2040 / RP2350",
		GPIOPrefix: "GP",
		AIRules: `Raspberry Pi Pico / RP2040 / RP2350 (pin names GP0, GP1, ...):
- Each GPIO has a FIXED list of peripheral functions; a function cannot be moved to any pin.
- PWM slices are shared: GPn and GPn+16 drive the same slice/channel (GP0-GP31).
- UART TX/RX sit on the first two pins of each group of four (GP0/1, GP4/5, GP8/9...); the other two are CTS/RTS. Only the RP2350 can also use those as TX/RX.
- ADC inputs are GP26-GP29 (the Pico header exposes GP26-GP28); on the RP2350B they are GP40-GP47 instead.
- GPIOs are 3.3V and not 5V tolerant (RP2350 has some 5V-tolerant inputs when powered).
- Pico W / Pico 2 W: GP23, GP24, GP25 and GP29 are used by the CYW43 wireless chip; the LED is on the wireless chip, not GP25.`,
	},
	FamilyTeensy: {
		Name:       "PJRC Teensy",
		GPIOPrefix: "pin ",
		AIRules: `Teensy 4.x (pin names are Arduino pin numbers: pin 0, pin 1, ...):
- Each pin has fixed peripheral functions (SerialN, SPI, Wire, CAN, FlexPWM).
- Pins are 3.3V only and NOT 5V tolerant.
- Pins 24-33 on Teensy 4.0 are bottom solder pads.`,
	},
	FamilyESP32: {
		Name:       "Espressif ESP32",
		GPIOPrefix: "GPIO",
		AIRules: `Espressif ESP32 / ESP32-S3 / ESP32-C3 / ESP32-C6 (pin names GPIO0, GPIO1, ...):
- UART, SPI, I2C, LEDC PWM and TWAI can be routed to almost any output-capable GPIO through the GPIO matrix.
  The IO_MUX pins for SPI are faster (up to 80 MHz vs ~40 MHz through the matrix); prefer them for fast SPI.
- ADC, DAC and touch pins are fixed. ADC2 cannot be used while Wi-Fi is running, so prefer ADC1 pins for analog input.
- Avoid strapping pins for signals that are pulled or driven at reset (ESP32: GPIO0, 2, 5, 12, 15; S3: GPIO0, 3, 45, 46; C3: GPIO2, 8, 9; C6: GPIO4, 5, 8, 9, 15).
  ESP32 GPIO12 pulled high at boot selects 1.8V flash and stops the board booting.
- Classic ESP32 GPIO34-39 are input-only with no internal pull-ups. GPIO6-11 are the SPI flash and must not be used.
- The USB/UART bridge pins (UART0 TX/RX) and native USB D-/D+ pins are needed for programming and the console.
- Octal-PSRAM ESP32-S3 modules (N8R8, N16R8) use GPIO35-37 internally.`,
	},
}

// Info returns the family description.
func (f Family) Info() FamilyInfo { return families[f] }

// AllFamilies returns every family in display order.
func AllFamilies() []Family { return []Family{FamilyRP, FamilyTeensy, FamilyESP32} }

// GPIOName formats a GPIO number the way this board's documentation does.
func (s BoardSpec) GPIOName(gpio int) string {
	return fmt.Sprintf("%s%d", s.Family.Info().GPIOPrefix, gpio)
}

// PinForGPIO returns the pin carrying the given GPIO, if the board exposes it.
func (s BoardSpec) PinForGPIO(gpio int) (Pin, bool) {
	for _, p := range s.Pins {
		if p.IsGPIO && p.GPIO == gpio {
			return p, true
		}
	}
	return Pin{}, false
}

// CautionsFor returns the warnings that matter when the pin is used for fn:
// general warnings always, analog ones only for ADC use.
func (p Pin) CautionsFor(fn Function) []string {
	out := append([]string{}, p.Warnings...)
	if fn.Category == "ADC" {
		out = append(out, p.ADCWarnings...)
	}
	return out
}

// ─── Board layouts ────────────────────────────────────────────────────

// Layout says how a board's Pins slice maps onto its physical outline.
type Layout int

const (
	// LayoutDIP numbers pins down the left side, then up the right side
	// (U-shape, like a DIP IC or the Raspberry Pi Pico).
	LayoutDIP Layout = iota
	// LayoutColumns lists the left header top→bottom, then the right
	// header top→bottom (Espressif DevKits: J1 then J3).
	LayoutColumns
	// LayoutRows lists pins row by row: left, right, left, right…
	// (Teensy's physical numbering).
	LayoutRows
	// LayoutQFN is a bare chip package drawn on four sides.
	LayoutQFN
)

// HeaderSides splits the board's pins into the left and right header
// columns (both ordered top→bottom) plus any extra pads that are not on
// an edge header (e.g. Teensy's bottom solder pads).
func (s BoardSpec) HeaderSides() (left, right, extra []Pin) {
	n := s.HeaderPins
	if n <= 0 || n > len(s.Pins) {
		n = len(s.Pins)
	}
	header := s.Pins[:n]
	extra = s.Pins[n:]
	half := n / 2

	switch s.Layout {
	case LayoutColumns:
		left = append(left, header[:half]...)
		right = append(right, header[half:]...)
	case LayoutRows:
		for i, p := range header {
			if i%2 == 0 {
				left = append(left, p)
			} else {
				right = append(right, p)
			}
		}
	default: // LayoutDIP
		left = append(left, header[:half]...)
		for i := n - 1; i >= half; i-- {
			right = append(right, header[i])
		}
	}
	return left, right, extra
}

// ─── Categories ───────────────────────────────────────────────────────

// categoryOrder is the display order of peripheral categories.
var categoryOrder = []string{"SPI", "I2C", "UART", "PWM", "ADC", "DAC", "Touch", "CAN"}

// Categories returns the peripheral categories this board offers, in
// display order. GPIO and PIO are left out: they are available on every
// pin and are not assigned individually.
func (s BoardSpec) Categories() []string {
	present := map[string]bool{}
	for _, p := range s.Pins {
		for _, f := range p.Functions {
			present[f.Category] = true
		}
	}
	var out []string
	for _, c := range categoryOrder {
		if present[c] {
			out = append(out, c)
		}
	}
	return out
}
