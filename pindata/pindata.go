// Package pindata provides pin mapping data for microcontroller boards and
// bare chips: Raspberry Pi RP2040/RP2350 (Pico, Pico W, Pico 2, Pico 2 W),
// PJRC Teensy 4.0 and Espressif ESP32 / -S3 / -C3 / -C6 DevKits.
//
// The package has no UI imports, so it can be tested and reused on its own.
package pindata

import (
	"fmt"
	"strconv"
)

// Board identifies a specific board or bare chip variant.
//
// New values are appended at the end so existing numbers never change.
type Board int

const (
	Pico           Board = iota // RP2040-based Pico board
	Pico2                       // RP2350A-based Pico 2 board
	RP2040Chip                  // Bare RP2040 chip (30 GPIOs)
	RP2350AChip                 // Bare RP2350A chip (30 GPIOs)
	RP2350BChip                 // Bare RP2350B chip (48 GPIOs)
	PicoW                       // Pico W (RP2040 + CYW43439 wireless)
	Pico2W                      // Pico 2 W (RP2350A + CYW43439 wireless)
	Teensy40                    // PJRC Teensy 4.0 (i.MX RT1062)
	ESP32DevKitC                // ESP32-DevKitC V4 (ESP32-WROOM-32E)
	ESP32S3DevKitC              // ESP32-S3-DevKitC-1 (ESP32-S3-WROOM-1)
	ESP32C3DevKitM              // ESP32-C3-DevKitM-1 (ESP32-C3-MINI-1)
	ESP32C6DevKitC              // ESP32-C6-DevKitC-1 (ESP32-C6-WROOM-1)
)

// AllBoards returns every supported board in the order the UI lists them.
func AllBoards() []Board {
	return []Board{
		Pico, PicoW, Pico2, Pico2W,
		RP2040Chip, RP2350AChip, RP2350BChip,
		Teensy40,
		ESP32DevKitC, ESP32S3DevKitC, ESP32C3DevKitM, ESP32C6DevKitC,
	}
}

func (b Board) String() string { return GetSpec(b).Name }

// ShortName is the compact name used in the board dropdown.
func (b Board) ShortName() string { return GetSpec(b).ShortName }

// IsChip returns true for bare chip variants (no physical board layout).
func (b Board) IsChip() bool {
	return b == RP2040Chip || b == RP2350AChip || b == RP2350BChip
}

// Function describes a peripheral function a GPIO can serve.
type Function struct {
	Name     string // e.g. "SPI0 RX", "I2C0 SDA", "UART0 TX"
	Category string // "SPI", "I2C", "UART", "PWM", "ADC", "DAC", "Touch", "CAN", "PIO", "GPIO"

	// Routed is true when the function reaches this pin through a
	// GPIO matrix (ESP32) rather than being wired to it. Routed
	// functions are available on many pins, so labels leave them out.
	// The same function on its dedicated IO_MUX pin has Routed=false.
	Routed bool
}

// Pin represents a single physical pin on a header or package.
type Pin struct {
	PhysicalPin int        // 1-based position (see BoardSpec.Layout)
	Label       string     // Silk-screen label, e.g. "GP0", "IO12", "GND"
	GPIO        int        // GPIO number (-1 for power/ground pins)
	IsGPIO      bool       // true if this is a user-accessible GPIO
	IsPower     bool       // true for power pins (3V3, VSYS, VBUS)
	IsGround    bool       // true for GND pins
	IsSpecial   bool       // true for RUN, EN, flash pins, etc.
	Functions   []Function // available peripheral functions
	ADCChannel  int        // ADC channel number (-1 if not ADC capable)
	PWMSlice    int        // PWM slice number (-1 if not applicable)
	PWMChannel  string     // "A" or "B" within the slice

	// Warnings are pitfalls worth knowing before using the pin
	// (strapping pin, input-only, used by flash or wireless...).
	Warnings []string
	// ADCWarnings apply only when the pin is used as an analog input
	// (e.g. ESP32 ADC2 is unavailable while Wi-Fi runs).
	ADCWarnings []string
	// Notes are neutral facts (onboard LED, fastest SPI path...).
	Notes []string
}

// BoardSpec holds the complete specification for a board variant.
type BoardSpec struct {
	Board       Board
	Family      Family
	Name        string // full name, e.g. "ESP32-S3-DevKitC-1"
	ShortName   string // dropdown label
	Chip        string
	FlashKB     int
	RAMKB       int
	CPUCores    int
	CPUArch     string
	MaxClockMHz int
	PWMChannels int
	PIOBlocks   int
	PIOSMs      int // state machines per PIO block
	USBSupport  bool
	Wireless    string // e.g. "Wi-Fi 4 + BLE 5"; empty if none
	Pins        []Pin

	// Physical layout used by the pinout diagram.
	Layout     Layout
	HeaderPins int     // pins on the two edge headers; the rest are extra pads
	BoardWMM   float64 // board width in mm
	BoardLMM   float64 // board length in mm
	FirstPinMM float64 // distance from the top edge to the first pin centre
	TopEdge    string  // what sits at the top edge in the diagram ("USB", "Antenna")

	// SpecLine is a family-specific one-line summary (PIO blocks for RP,
	// GPIO matrix for ESP32...). DataNote warns when pin data was entered
	// by hand and should be checked against the vendor's documentation.
	SpecLine string
	DataNote string
}

// GetSpec returns the full board specification for the given board or chip.
func GetSpec(b Board) BoardSpec {
	switch b {
	case Pico, PicoW, Pico2, Pico2W, RP2040Chip, RP2350AChip, RP2350BChip:
		return rpSpec(b)
	case Teensy40:
		return teensy40Spec()
	case ESP32DevKitC:
		return esp32DevKitCSpec()
	case ESP32S3DevKitC:
		return esp32S3DevKitCSpec()
	case ESP32C3DevKitM:
		return esp32C3DevKitMSpec()
	case ESP32C6DevKitC:
		return esp32C6DevKitCSpec()
	}
	return rpSpec(Pico)
}

// rpSpec builds the Raspberry Pi boards and bare chips.
func rpSpec(b Board) BoardSpec {
	rp2040 := BoardSpec{
		Family: FamilyRP, Chip: "RP2040", RAMKB: 264, CPUCores: 2,
		CPUArch: "ARM Cortex-M0+", MaxClockMHz: 133, PWMChannels: 16,
		PIOBlocks: 2, PIOSMs: 4, USBSupport: true,
	}
	rp2350 := BoardSpec{
		Family: FamilyRP, Chip: "RP2350A", RAMKB: 520, CPUCores: 2,
		CPUArch: "ARM Cortex-M33 / Hazard3 RISC-V", MaxClockMHz: 150, PWMChannels: 24,
		PIOBlocks: 3, PIOSMs: 4, USBSupport: true,
	}
	pico := func(base BoardSpec, name, short string, flashKB int, wireless bool) BoardSpec {
		s := base
		s.Name, s.ShortName, s.FlashKB = name, short, flashKB
		io := rp2040IO
		if base.Chip != "RP2040" {
			io = rp2350aIO
		}
		s.Pins = buildPins(io)
		s.Layout, s.HeaderPins = LayoutDIP, 40
		s.BoardWMM, s.BoardLMM, s.FirstPinMM = 21, 52.3, 1.37
		s.TopEdge = "USB"
		if wireless {
			s.Wireless = "Wi-Fi 4 + Bluetooth 5.2 (CYW43439)"
			s.DataNote = "Wireless chip uses GP23, GP24, GP25 and GP29 internally; the LED is on the CYW43 (WL_GPIO0), not GP25."
		}
		return s
	}
	chip := func(base BoardSpec, name, chipName string, pins []Pin) BoardSpec {
		s := base
		s.Name, s.ShortName, s.Chip = name, name, chipName
		s.Pins = pins
		s.Layout = LayoutQFN
		return s
	}

	var s BoardSpec
	switch b {
	case PicoW:
		s = pico(rp2040, "Raspberry Pi Pico W", "Pico W", 2048, true)
	case Pico2:
		s = pico(rp2350, "Raspberry Pi Pico 2", "Pico 2", 4096, false)
	case Pico2W:
		s = pico(rp2350, "Raspberry Pi Pico 2 W", "Pico 2 W", 4096, true)
	case RP2040Chip:
		s = chip(rp2040, "RP2040", "RP2040", buildRP2040QFN56())
	case RP2350AChip:
		s = chip(rp2350, "RP2350A", "RP2350A", buildRP2350AQFN60())
	case RP2350BChip:
		s = chip(rp2350, "RP2350B", "RP2350B", buildRP2350BQFN80())
	default:
		s = pico(rp2040, "Raspberry Pi Pico", "Pico", 2048, false)
	}
	s.Board = b
	s.SpecLine = fmtSpecLine("PIO: %d blocks x %d SMs  |  PWM channels: %d", s.PIOBlocks, s.PIOSMs, s.PWMChannels)
	return s
}

// GPIOPins returns only the user-accessible GPIO pins.
func GPIOPins(spec BoardSpec) []Pin {
	var out []Pin
	for _, p := range spec.Pins {
		if p.IsGPIO {
			out = append(out, p)
		}
	}
	return out
}

// PinsForCategory returns GPIO pins that support the given function category.
func PinsForCategory(spec BoardSpec, category string) []Pin {
	var out []Pin
	for _, p := range spec.Pins {
		if !p.IsGPIO {
			continue
		}
		for _, f := range p.Functions {
			if f.Category == category {
				out = append(out, p)
				break
			}
		}
	}
	return out
}

// FunctionsForGPIO returns all available functions for a given GPIO number.
func FunctionsForGPIO(spec BoardSpec, gpio int) []Function {
	for _, p := range spec.Pins {
		if p.GPIO == gpio {
			return p.Functions
		}
	}
	return nil
}

// PinConflict describes a conflict when two peripherals share a GPIO.
type PinConflict struct {
	GPIO      int
	Function1 Function
	Function2 Function
}

// CheckConflicts checks a set of selected (gpio, function) pairs for conflicts.
func CheckConflicts(selections map[int]Function) []PinConflict {
	var conflicts []PinConflict
	gpioUsage := make(map[int]Function)
	for gpio, fn := range selections {
		if existing, ok := gpioUsage[gpio]; ok {
			conflicts = append(conflicts, PinConflict{
				GPIO:      gpio,
				Function1: existing,
				Function2: fn,
			})
		} else {
			gpioUsage[gpio] = fn
		}
	}
	return conflicts
}

func power(label string) Pin {
	return Pin{Label: label, GPIO: -1, IsPower: true}
}

func ground() Pin {
	return Pin{Label: "GND", GPIO: -1, IsGround: true}
}

func special(label string) Pin {
	return Pin{Label: label, GPIO: -1, IsSpecial: true}
}

func itoa(n int) string { return strconv.Itoa(n) }

func fmtSpecLine(format string, args ...any) string { return fmt.Sprintf(format, args...) }

// buildPins constructs the 40-pin Pico header in physical order (left =
// odd, right = even, looking from the top). The Pico and Pico 2 share the
// same physical pinout; io supplies the die's function table.
func buildPins(io rpIO) []Pin {
	pins := []Pin{
		// Pin 1-2
		rpGPIO(0, io),
		rpGPIO(1, io),
		// Pin 3-4
		ground(),
		rpGPIO(2, io),
		// Pin 5-6
		rpGPIO(3, io),
		rpGPIO(4, io),
		// Pin 7-8
		rpGPIO(5, io),
		ground(),
		// Pin 9-10
		rpGPIO(6, io),
		rpGPIO(7, io),
		// Pin 11-12
		rpGPIO(8, io),
		rpGPIO(9, io),
		// Pin 13-14
		ground(),
		rpGPIO(10, io),
		// Pin 15-16
		rpGPIO(11, io),
		rpGPIO(12, io),
		// Pin 17-18
		rpGPIO(13, io),
		ground(),
		// Pin 19-20
		rpGPIO(14, io),
		rpGPIO(15, io),
		// Pin 21-22
		rpGPIO(16, io),
		rpGPIO(17, io),
		// Pin 23-24
		ground(),
		rpGPIO(18, io),
		// Pin 25-26
		rpGPIO(19, io),
		rpGPIO(20, io),
		// Pin 27-28
		rpGPIO(21, io),
		ground(),
		// Pin 29-30
		rpGPIO(22, io),
		special("RUN"),
		// Pin 31-32
		rpGPIO(26, io),
		rpGPIO(27, io),
		// Pin 33-34
		ground(),
		rpGPIO(28, io),
		// Pin 35-36
		special("ADC_VREF"),
		power("3V3(OUT)"),
		// Pin 37-38
		special("3V3_EN"),
		ground(),
		// Pin 39-40
		power("VSYS"),
		power("VBUS"),
	}

	// Assign physical pin numbers
	for i := range pins {
		pins[i].PhysicalPin = i + 1
	}

	return pins
}

// CategoryColor returns a hex color string for a function category.
func CategoryColor(category string) uint32 {
	switch category {
	case "SPI":
		return 0xFF9800 // orange
	case "I2C":
		return 0x2196F3 // blue
	case "UART":
		return 0x4CAF50 // green
	case "PWM":
		return 0x9C27B0 // purple
	case "ADC":
		return 0xF44336 // red
	case "PIO":
		return 0x00BCD4 // teal
	case "DAC":
		return 0xE91E63 // pink
	case "Touch":
		return 0x795548 // brown
	case "CAN":
		return 0x3F51B5 // indigo
	case "GPIO":
		return 0x607D8B // blue-grey
	default:
		return 0x9E9E9E // grey
	}
}

// AllCategories returns the list of peripheral categories.
func AllCategories() []string {
	return append([]string{"GPIO"}, append(append([]string{}, categoryOrder...), "PIO")...)
}
