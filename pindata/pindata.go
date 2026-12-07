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
		s.Pins = buildPins()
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

func gpio(num int, funcs []Function, adcCh, pwmSlice int, pwmCh string) Pin {
	label := "GP" + itoa(num)
	return Pin{
		Label:      label,
		GPIO:       num,
		IsGPIO:     true,
		Functions:  funcs,
		ADCChannel: adcCh,
		PWMSlice:   pwmSlice,
		PWMChannel: pwmCh,
	}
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

// buildPins constructs the 40-pin header in physical order.
// The Pico and Pico 2 share the same physical pinout.
func buildPins() []Pin {
	// SPI bus assignments repeat every 8 GPIOs:
	//   GP0-GP7:  SPI0 (RX=0,4  CSn=1,5  SCK=2,6  TX=3,7)
	//   GP8-GP15: SPI1 (RX=8,12 CSn=9,13 SCK=10,14 TX=11,15)
	//   GP16-GP23: SPI0 (RX=16,20 CSn=17,21 SCK=18,22 TX=19,23)

	// I2C bus assignments repeat every 8 GPIOs:
	//   Even GPIOs: SDA, Odd GPIOs: SCL
	//   GP0-GP7:  I2C0 (0,1) I2C1 (2,3) I2C0 (4,5) I2C1 (6,7)
	//   GP8-GP15: I2C0 (8,9) I2C1 (10,11) I2C0 (12,13) I2C1 (14,15)

	// UART assignments:
	//   GP0,1:   UART0 TX,RX
	//   GP4,5:   UART1 TX,RX
	//   GP8,9:   UART1 TX,RX
	//   GP12,13: UART0 TX,RX
	//   GP16,17: UART0 TX,RX
	//   GP20,21: UART1 TX,RX

	// PWM slices: GPIO / 2 (mod 8 for RP2040), channel A=even B=odd

	spi := func(bus, role int) Function {
		busStr := itoa(bus)
		roles := []string{"RX", "CSn", "SCK", "TX"}
		return Function{Name: "SPI" + busStr + " " + roles[role], Category: "SPI"}
	}

	i2c := func(bus int, isSCL bool) Function {
		busStr := itoa(bus)
		pin := "SDA"
		if isSCL {
			pin = "SCL"
		}
		return Function{Name: "I2C" + busStr + " " + pin, Category: "I2C"}
	}

	uart := func(bus int, isTX bool) Function {
		busStr := itoa(bus)
		dir := "RX"
		if isTX {
			dir = "TX"
		}
		return Function{Name: "UART" + busStr + " " + dir, Category: "UART"}
	}

	pwm := func(slice int, ch string) Function {
		return Function{Name: "PWM" + itoa(slice) + " " + ch, Category: "PWM"}
	}

	adc := func(ch int) Function {
		return Function{Name: "ADC" + itoa(ch), Category: "ADC"}
	}

	pio := Function{Name: "PIO", Category: "PIO"}
	gpioF := Function{Name: "GPIO", Category: "GPIO"}

	// Build all 40 pins in physical order (left=odd, right=even looking from top)
	pins := []Pin{
		// Pin 1-2
		gpio(0, []Function{gpioF, spi(0, 0), i2c(0, false), uart(0, true), pwm(0, "A"), pio}, -1, 0, "A"),
		gpio(1, []Function{gpioF, spi(0, 1), i2c(0, true), uart(0, false), pwm(0, "B"), pio}, -1, 0, "B"),
		// Pin 3-4
		ground(),
		gpio(2, []Function{gpioF, spi(0, 2), i2c(1, false), uart(0, false), pwm(1, "A"), pio}, -1, 1, "A"),
		// Pin 5-6
		gpio(3, []Function{gpioF, spi(0, 3), i2c(1, true), uart(0, true), pwm(1, "B"), pio}, -1, 1, "B"),
		gpio(4, []Function{gpioF, spi(0, 0), i2c(0, false), uart(1, true), pwm(2, "A"), pio}, -1, 2, "A"),
		// Pin 7-8
		gpio(5, []Function{gpioF, spi(0, 1), i2c(0, true), uart(1, false), pwm(2, "B"), pio}, -1, 2, "B"),
		ground(),
		// Pin 9-10
		gpio(6, []Function{gpioF, spi(0, 2), i2c(1, false), uart(1, false), pwm(3, "A"), pio}, -1, 3, "A"),
		gpio(7, []Function{gpioF, spi(0, 3), i2c(1, true), uart(1, true), pwm(3, "B"), pio}, -1, 3, "B"),
		// Pin 11-12
		gpio(8, []Function{gpioF, spi(1, 0), i2c(0, false), uart(1, true), pwm(4, "A"), pio}, -1, 4, "A"),
		gpio(9, []Function{gpioF, spi(1, 1), i2c(0, true), uart(1, false), pwm(4, "B"), pio}, -1, 4, "B"),
		// Pin 13-14
		ground(),
		gpio(10, []Function{gpioF, spi(1, 2), i2c(1, false), uart(1, false), pwm(5, "A"), pio}, -1, 5, "A"),
		// Pin 15-16
		gpio(11, []Function{gpioF, spi(1, 3), i2c(1, true), uart(1, true), pwm(5, "B"), pio}, -1, 5, "B"),
		gpio(12, []Function{gpioF, spi(1, 0), i2c(0, false), uart(0, true), pwm(6, "A"), pio}, -1, 6, "A"),
		// Pin 17-18
		gpio(13, []Function{gpioF, spi(1, 1), i2c(0, true), uart(0, false), pwm(6, "B"), pio}, -1, 6, "B"),
		ground(),
		// Pin 19-20
		gpio(14, []Function{gpioF, spi(1, 2), i2c(1, false), uart(0, false), pwm(7, "A"), pio}, -1, 7, "A"),
		gpio(15, []Function{gpioF, spi(1, 3), i2c(1, true), uart(0, true), pwm(7, "B"), pio}, -1, 7, "B"),
		// Pin 21-22
		gpio(16, []Function{gpioF, spi(0, 0), i2c(0, false), uart(0, true), pwm(0, "A"), pio}, -1, 0, "A"),
		gpio(17, []Function{gpioF, spi(0, 1), i2c(0, true), uart(0, false), pwm(0, "B"), pio}, -1, 0, "B"),
		// Pin 23-24
		ground(),
		gpio(18, []Function{gpioF, spi(0, 2), i2c(1, false), uart(0, false), pwm(1, "A"), pio}, -1, 1, "A"),
		// Pin 25-26
		gpio(19, []Function{gpioF, spi(0, 3), i2c(1, true), uart(0, true), pwm(1, "B"), pio}, -1, 1, "B"),
		gpio(20, []Function{gpioF, spi(0, 0), i2c(0, false), uart(1, true), pwm(2, "A"), pio}, -1, 2, "A"),
		// Pin 27-28
		gpio(21, []Function{gpioF, spi(0, 1), i2c(0, true), uart(1, false), pwm(2, "B"), pio}, -1, 2, "B"),
		ground(),
		// Pin 29-30
		gpio(22, []Function{gpioF, spi(0, 2), i2c(1, false), uart(1, false), pwm(3, "A"), pio}, -1, 3, "A"),
		special("RUN"),
		// Pin 31-32
		gpio(26, []Function{gpioF, spi(1, 2), i2c(1, false), uart(1, false), pwm(5, "A"), pio, adc(0)}, 0, 5, "A"),
		gpio(27, []Function{gpioF, spi(1, 3), i2c(1, true), uart(1, true), pwm(5, "B"), pio, adc(1)}, 1, 5, "B"),
		// Pin 33-34
		ground(),
		gpio(28, []Function{gpioF, spi(1, 0), i2c(0, false), uart(0, true), pwm(6, "A"), pio, adc(2)}, 2, 6, "A"),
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
