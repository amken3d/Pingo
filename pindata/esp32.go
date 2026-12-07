package pindata

// ┌──────────────────────────────────────────────────────────────────────┐
// │  esp32.go — Espressif ESP32 / ESP32-S3 / ESP32-C3 / ESP32-C6 DevKits │
// │                                                                      │
// │  ESP32 chips differ from the RP2040 in one important way: UART, SPI, │
// │  I2C, LEDC (PWM) and TWAI (CAN) signals go through a GPIO matrix and │
// │  can be put on almost any GPIO. Only analog functions (ADC, DAC,     │
// │  touch) are tied to specific pins, and each SPI/UART also has one    │
// │  set of IO_MUX pins that bypass the matrix and run faster.           │
// │                                                                      │
// │  So for ESP32 the hard part of choosing pins is avoiding hazards:    │
// │  strapping pins, input-only pins, flash/PSRAM pins, USB and console  │
// │  pins, and ADC2 (unusable while Wi-Fi runs). Those are recorded as   │
// │  Pin.Warnings so the UI can show them.                               │
// │                                                                      │
// │  Sources: Espressif DevKit user guides (header tables) and chip      │
// │  datasheets (IO_MUX, strapping, ADC/touch maps). Entered by hand —   │
// │  check the official pinout before committing to hardware.            │
// └──────────────────────────────────────────────────────────────────────┘

import (
	"fmt"
	"strconv"
	"strings"
)

// espChip holds what one ESP32 variant can do, independent of the board.
type espChip struct {
	uarts []int // UART controllers available through the matrix
	spis  []int // general-purpose SPI hosts (SPI2 = FSPI/HSPI, SPI3 = VSPI)
	i2cs  []int
	ledc  int   // LEDC PWM channels
	twai  []int // TWAI (CAN) controllers

	inputOnly map[int]bool
	adc       map[int]string   // GPIO → "ADC1 CH0"
	touch     map[int]string   // GPIO → "T0"
	dac       map[int]string   // GPIO → "DAC1"
	iomux     map[int][]string // GPIO → functions on their dedicated IO_MUX pin
	warn      map[int][]string
	note      map[int][]string
	adc2Warn  string
}

// routedFunctions lists every matrix-routable function a GPIO can take.
// Input-only pins get only the input signals.
func (c espChip) routedFunctions(gpio int) []Function {
	in := c.inputOnly[gpio]
	var fs []Function
	add := func(name, cat string, isInput bool) {
		if in && !isInput {
			return
		}
		fs = append(fs, Function{Name: name, Category: cat, Routed: true})
	}
	for _, u := range c.uarts {
		add(fmt.Sprintf("UART%d TX", u), "UART", false)
		add(fmt.Sprintf("UART%d RX", u), "UART", true)
	}
	for _, s := range c.spis {
		add(fmt.Sprintf("SPI%d MOSI", s), "SPI", false)
		add(fmt.Sprintf("SPI%d MISO", s), "SPI", true)
		add(fmt.Sprintf("SPI%d SCK", s), "SPI", false)
		add(fmt.Sprintf("SPI%d CS", s), "SPI", false)
	}
	for _, i := range c.i2cs {
		add(fmt.Sprintf("I2C%d SDA", i), "I2C", false)
		add(fmt.Sprintf("I2C%d SCL", i), "I2C", false)
	}
	for ch := 0; ch < c.ledc; ch++ {
		add(fmt.Sprintf("LEDC CH%d", ch), "PWM", false)
	}
	for _, t := range c.twai {
		name := "TWAI"
		if len(c.twai) > 1 {
			name = fmt.Sprintf("TWAI%d", t)
		}
		add(name+" TX", "CAN", false)
		add(name+" RX", "CAN", true)
	}
	return fs
}

// gpioPin builds a GPIO pin with its fixed, IO_MUX and routed functions,
// warnings and notes.
func (c espChip) gpioPin(gpio int, label string) Pin {
	p := Pin{Label: label, GPIO: gpio, IsGPIO: true, ADCChannel: -1, PWMSlice: -1}
	p.Functions = append(p.Functions, Function{Name: "GPIO", Category: "GPIO"})

	if name, ok := c.adc[gpio]; ok {
		p.Functions = append(p.Functions, Function{Name: name, Category: "ADC"})
		if ch, err := strconv.Atoi(name[strings.LastIndex(name, "CH")+2:]); err == nil {
			p.ADCChannel = ch
		}
		if strings.HasPrefix(name, "ADC2") && c.adc2Warn != "" {
			p.ADCWarnings = append(p.ADCWarnings, c.adc2Warn)
		}
	}
	if name, ok := c.dac[gpio]; ok {
		p.Functions = append(p.Functions, Function{Name: name, Category: "DAC"})
	}
	if name, ok := c.touch[gpio]; ok {
		p.Functions = append(p.Functions, Function{Name: "Touch " + name, Category: "Touch"})
	}

	// IO_MUX functions replace their routed twin on this pin.
	native := map[string]bool{}
	for _, name := range c.iomux[gpio] {
		native[name] = true
		cat := strings.TrimRight(strings.Fields(name)[0], "0123456789")
		p.Functions = append(p.Functions, Function{Name: name, Category: cat})
		p.Notes = append(p.Notes, fmt.Sprintf("IO_MUX pin for %s: fastest path (SPI up to 80 MHz; matrix-routed SPI is limited to about 40 MHz).", name))
	}
	for _, f := range c.routedFunctions(gpio) {
		if !native[f.Name] {
			p.Functions = append(p.Functions, f)
		}
	}

	if c.inputOnly[gpio] {
		p.Warnings = append(p.Warnings, "Input only: no output driver and no internal pull-up or pull-down.")
	}
	p.Warnings = append(p.Warnings, c.warn[gpio]...)
	p.Notes = append(p.Notes, c.note[gpio]...)
	return p
}

// buildHeader turns header token lists into pins (left header first, then
// right header, both top→bottom — LayoutColumns).
//
// Tokens:
//
//	"GND"            ground
//	"3V3", "5V"      power
//	"EN", "RST", "NC" special pin
//	"IO12"           GPIO12 labelled IO12
//	"TX=43"          GPIO43 labelled TX
//	"FLASH:SD2=9"    GPIO9 wired to the module's SPI flash (not usable)
func (c espChip) buildHeader(left, right []string) []Pin {
	var pins []Pin
	for _, tok := range append(append([]string{}, left...), right...) {
		pins = append(pins, c.parseToken(tok))
	}
	for i := range pins {
		pins[i].PhysicalPin = i + 1
	}
	return pins
}

func (c espChip) parseToken(tok string) Pin {
	switch tok {
	case "GND":
		return ground()
	case "3V3", "5V":
		return power(tok)
	case "EN", "RST":
		p := special(tok)
		p.Notes = []string{"Chip reset: pull low to reset. Wired to the RST/EN button."}
		return p
	case "NC":
		return special("NC")
	}
	if strings.HasPrefix(tok, "FLASH:") {
		label, num, _ := strings.Cut(strings.TrimPrefix(tok, "FLASH:"), "=")
		p := special(fmt.Sprintf("%s (GPIO%s)", label, num))
		p.Warnings = []string{"Connected to the module's SPI flash. Using it will crash the chip."}
		return p
	}
	if label, num, ok := strings.Cut(tok, "="); ok {
		n, _ := strconv.Atoi(num)
		return c.gpioPin(n, label)
	}
	if strings.HasPrefix(tok, "IO") {
		n, _ := strconv.Atoi(tok[2:])
		return c.gpioPin(n, tok)
	}
	return special(tok)
}

const espDataNote = "ESP32 pin data was entered by hand from Espressif's DevKit user guides and datasheets. Check the official pinout before committing to hardware."

// seq maps GPIOs first..first+n-1 to "<prefix><start+i>".
func seq(first, n, start int, prefix string) map[int]string {
	m := map[int]string{}
	for i := 0; i < n; i++ {
		m[first+i] = fmt.Sprintf("%s%d", prefix, start+i)
	}
	return m
}

func merge(ms ...map[int]string) map[int]string {
	out := map[int]string{}
	for _, m := range ms {
		for k, v := range m {
			out[k] = v
		}
	}
	return out
}

// ─── ESP32 (classic) — ESP32-DevKitC V4 ──────────────────────────────

func esp32DevKitCSpec() BoardSpec {
	chip := espChip{
		uarts: []int{0, 1, 2}, spis: []int{2, 3}, i2cs: []int{0, 1}, ledc: 16, twai: []int{0},
		inputOnly: map[int]bool{34: true, 35: true, 36: true, 39: true},
		adc: map[int]string{
			36: "ADC1 CH0", 39: "ADC1 CH3", 32: "ADC1 CH4", 33: "ADC1 CH5", 34: "ADC1 CH6", 35: "ADC1 CH7",
			4: "ADC2 CH0", 0: "ADC2 CH1", 2: "ADC2 CH2", 15: "ADC2 CH3", 13: "ADC2 CH4",
			12: "ADC2 CH5", 14: "ADC2 CH6", 27: "ADC2 CH7", 25: "ADC2 CH8", 26: "ADC2 CH9",
		},
		touch: map[int]string{4: "T0", 0: "T1", 2: "T2", 15: "T3", 13: "T4", 12: "T5", 14: "T6", 27: "T7", 33: "T8", 32: "T9"},
		dac:   map[int]string{25: "DAC1", 26: "DAC2"},
		iomux: map[int][]string{
			1: {"UART0 TX"}, 3: {"UART0 RX"}, 17: {"UART2 TX"}, 16: {"UART2 RX"},
			12: {"SPI2 MISO"}, 13: {"SPI2 MOSI"}, 14: {"SPI2 SCK"}, 15: {"SPI2 CS"},
			19: {"SPI3 MISO"}, 23: {"SPI3 MOSI"}, 18: {"SPI3 SCK"}, 5: {"SPI3 CS"},
		},
		warn: map[int][]string{
			0:  {"Strapping pin: must be high at reset to boot from flash (low enters download mode). Wired to the BOOT button."},
			2:  {"Strapping pin: must be low or floating at reset to enter download mode."},
			5:  {"Strapping pin: sets SDIO slave timing at reset; avoid strong pull-downs."},
			12: {"Strapping pin (MTDI): if pulled high at reset it selects 1.8V flash and the board will not boot."},
			15: {"Strapping pin (MTDO): pulled low at reset it silences the boot log."},
			1:  {"UART0 TX to the USB-UART bridge: used for flashing and the serial console."},
			3:  {"UART0 RX from the USB-UART bridge: used for flashing and the serial console."},
			16: {"Used for PSRAM on ESP32-WROVER modules (free on WROOM-32)."},
			17: {"Used for PSRAM on ESP32-WROVER modules (free on WROOM-32)."},
		},
		note: map[int][]string{
			21: {"Arduino default I2C SDA."},
			22: {"Arduino default I2C SCL."},
			12: {"JTAG TDI."}, 13: {"JTAG TCK."}, 14: {"JTAG TMS."}, 15: {"JTAG TDO."},
		},
		adc2Warn: "ADC2 channel: cannot be read while Wi-Fi is running. Prefer ADC1 pins (GPIO32-39).",
	}
	left := []string{"3V3", "EN", "SVP=36", "SVN=39", "IO34", "IO35", "IO32", "IO33", "IO25", "IO26",
		"IO27", "IO14", "IO12", "GND", "IO13", "FLASH:SD2=9", "FLASH:SD3=10", "FLASH:CMD=11", "5V"}
	right := []string{"GND", "IO23", "IO22", "TX=1", "RX=3", "IO21", "GND", "IO19", "IO18", "IO5",
		"IO17", "IO16", "IO4", "IO0", "IO2", "IO15", "FLASH:SD1=8", "FLASH:SD0=7", "FLASH:CLK=6"}

	return BoardSpec{
		Board: ESP32DevKitC, Family: FamilyESP32,
		Name: "ESP32-DevKitC V4", ShortName: "ESP32 DevKitC", Chip: "ESP32 (WROOM-32E)",
		FlashKB: 4096, RAMKB: 520, CPUCores: 2, CPUArch: "Xtensa LX6", MaxClockMHz: 240,
		PWMChannels: 16, USBSupport: false, Wireless: "Wi-Fi 4 + Bluetooth 4.2 (Classic + BLE)",
		Pins:   chip.buildHeader(left, right),
		Layout: LayoutColumns, HeaderPins: 38,
		BoardWMM: 27.9, BoardLMM: 54.4, FirstPinMM: 4.5, TopEdge: "Antenna",
		SpecLine: "GPIO matrix: 3 UART, 2 SPI (HSPI/VSPI), 2 I2C, 16 LEDC PWM, TWAI  |  ADC1 8 ch, ADC2 10 ch, 2 DAC, 10 touch",
		DataNote: espDataNote,
	}
}

// ─── ESP32-S3 — ESP32-S3-DevKitC-1 ───────────────────────────────────

func esp32S3DevKitCSpec() BoardSpec {
	psram := "Used by octal PSRAM on N8R8 / N16R8 modules; free only on modules without octal PSRAM."
	chip := espChip{
		uarts: []int{0, 1, 2}, spis: []int{2, 3}, i2cs: []int{0, 1}, ledc: 8, twai: []int{0},
		adc:   merge(seq(1, 10, 0, "ADC1 CH"), seq(11, 10, 0, "ADC2 CH")),
		touch: seq(1, 14, 1, "T"),
		iomux: map[int][]string{
			43: {"UART0 TX"}, 44: {"UART0 RX"},
			10: {"SPI2 CS"}, 11: {"SPI2 MOSI"}, 12: {"SPI2 SCK"}, 13: {"SPI2 MISO"},
		},
		warn: map[int][]string{
			0:  {"Strapping pin: low at reset enters download mode. Wired to the BOOT button."},
			3:  {"Strapping pin: selects the JTAG signal source at reset (with eFuses); avoid external pulls."},
			45: {"Strapping pin: sets the flash voltage (VDD_SPI) at reset; must stay low for 3.3V flash."},
			46: {"Strapping pin: must be low at reset for download mode; avoid pull-ups."},
			19: {"Native USB D-: used by the board's USB port (USB-Serial-JTAG / OTG)."},
			20: {"Native USB D+: used by the board's USB port (USB-Serial-JTAG / OTG)."},
			43: {"UART0 TX to the USB-UART bridge: used for flashing and the serial console."},
			44: {"UART0 RX from the USB-UART bridge: used for flashing and the serial console."},
			35: {psram}, 36: {psram}, 37: {psram},
		},
		note: map[int][]string{
			48: {"Onboard RGB LED (WS2812) on DevKitC-1 v1.0 boards."},
			38: {"Onboard RGB LED (WS2812) on DevKitC-1 v1.1 boards."},
			39: {"JTAG TCK by default; usable as GPIO."}, 40: {"JTAG TDO by default; usable as GPIO."},
			41: {"JTAG TDI by default; usable as GPIO."}, 42: {"JTAG TMS by default; usable as GPIO."},
		},
		adc2Warn: "ADC2 channel: Wi-Fi has priority on ADC2, so reads can fail while Wi-Fi is running. Prefer ADC1 pins (GPIO1-10).",
	}
	left := []string{"3V3", "3V3", "RST", "IO4", "IO5", "IO6", "IO7", "IO15", "IO16", "IO17", "IO18",
		"IO8", "IO3", "IO46", "IO9", "IO10", "IO11", "IO12", "IO13", "IO14", "5V", "GND"}
	right := []string{"GND", "TX=43", "RX=44", "IO1", "IO2", "IO42", "IO41", "IO40", "IO39", "IO38",
		"IO37", "IO36", "IO35", "IO0", "IO45", "IO48", "IO47", "IO21", "IO20", "IO19", "GND", "GND"}

	return BoardSpec{
		Board: ESP32S3DevKitC, Family: FamilyESP32,
		Name: "ESP32-S3-DevKitC-1", ShortName: "ESP32-S3 DevKitC-1", Chip: "ESP32-S3 (WROOM-1)",
		FlashKB: 8192, RAMKB: 512, CPUCores: 2, CPUArch: "Xtensa LX7", MaxClockMHz: 240,
		PWMChannels: 8, USBSupport: true, Wireless: "Wi-Fi 4 + Bluetooth 5 (LE)",
		Pins:   chip.buildHeader(left, right),
		Layout: LayoutColumns, HeaderPins: 44,
		BoardWMM: 25.4, BoardLMM: 69, FirstPinMM: 10, TopEdge: "Antenna",
		SpecLine: "GPIO matrix: 3 UART, 2 SPI, 2 I2C, 8 LEDC PWM, TWAI, USB OTG  |  ADC1 10 ch, ADC2 10 ch, 14 touch, no DAC",
		DataNote: espDataNote,
	}
}

// ─── ESP32-C3 — ESP32-C3-DevKitM-1 ───────────────────────────────────

func esp32C3DevKitMSpec() BoardSpec {
	chip := espChip{
		uarts: []int{0, 1}, spis: []int{2}, i2cs: []int{0}, ledc: 6, twai: []int{0},
		adc: merge(seq(0, 5, 0, "ADC1 CH"), map[int]string{5: "ADC2 CH0"}),
		iomux: map[int][]string{
			21: {"UART0 TX"}, 20: {"UART0 RX"},
			10: {"SPI2 CS"}, 7: {"SPI2 MOSI"}, 6: {"SPI2 SCK"}, 2: {"SPI2 MISO"},
		},
		warn: map[int][]string{
			2:  {"Strapping pin: sampled at reset; avoid pulling it low."},
			8:  {"Strapping pin: must be high at reset for download mode. Also drives the onboard RGB LED."},
			9:  {"Strapping pin: low at reset enters download mode. Wired to the BOOT button."},
			18: {"Native USB D-: USB-Serial-JTAG (used for flashing on boards without a UART bridge)."},
			19: {"Native USB D+: USB-Serial-JTAG (used for flashing on boards without a UART bridge)."},
			21: {"UART0 TX to the USB-UART bridge: used for flashing and the serial console."},
			20: {"UART0 RX from the USB-UART bridge: used for flashing and the serial console."},
		},
		note: map[int][]string{
			8: {"Onboard RGB LED (WS2812)."},
		},
		adc2Warn: "ADC2 on ESP32-C3 is not recommended: it is affected by chip errata and conflicts with Wi-Fi.",
	}
	left := []string{"GND", "3V3", "3V3", "IO2", "IO3", "GND", "RST", "GND", "IO0", "IO1", "IO10", "GND", "5V", "5V", "GND"}
	right := []string{"GND", "TX=21", "RX=20", "GND", "IO9", "IO8", "GND", "IO7", "IO6", "IO5", "IO4", "GND", "IO18", "IO19", "GND"}

	return BoardSpec{
		Board: ESP32C3DevKitM, Family: FamilyESP32,
		Name: "ESP32-C3-DevKitM-1", ShortName: "ESP32-C3 DevKitM-1", Chip: "ESP32-C3 (MINI-1)",
		FlashKB: 4096, RAMKB: 400, CPUCores: 1, CPUArch: "RISC-V (RV32IMC)", MaxClockMHz: 160,
		PWMChannels: 6, USBSupport: true, Wireless: "Wi-Fi 4 + Bluetooth 5 (LE)",
		Pins:   chip.buildHeader(left, right),
		Layout: LayoutColumns, HeaderPins: 30,
		BoardWMM: 25.4, BoardLMM: 48, FirstPinMM: 8, TopEdge: "Antenna",
		SpecLine: "GPIO matrix: 2 UART, 1 SPI, 1 I2C, 6 LEDC PWM, TWAI, USB-Serial-JTAG  |  ADC1 5 ch, no DAC or touch",
		DataNote: espDataNote,
	}
}

// ─── ESP32-C6 — ESP32-C6-DevKitC-1 ───────────────────────────────────

func esp32C6DevKitCSpec() BoardSpec {
	chip := espChip{
		uarts: []int{0, 1}, spis: []int{2}, i2cs: []int{0}, ledc: 6, twai: []int{0, 1},
		adc: seq(0, 7, 0, "ADC1 CH"),
		iomux: map[int][]string{
			16: {"UART0 TX"}, 17: {"UART0 RX"},
		},
		warn: map[int][]string{
			4:  {"Strapping pin (MTMS): sampled at reset; avoid strong external pulls."},
			5:  {"Strapping pin (MTDI): sampled at reset; avoid strong external pulls."},
			8:  {"Strapping pin: must be high at reset for download mode. Also drives the onboard RGB LED."},
			9:  {"Strapping pin: low at reset enters download mode. Wired to the BOOT button."},
			15: {"Strapping pin: selects the JTAG source at reset (with eFuses); avoid external pulls."},
			12: {"Native USB D-: used by the board's USB port (USB-Serial-JTAG)."},
			13: {"Native USB D+: used by the board's USB port (USB-Serial-JTAG)."},
			16: {"UART0 TX to the USB-UART bridge: used for flashing and the serial console."},
			17: {"UART0 RX from the USB-UART bridge: used for flashing and the serial console."},
		},
		note: map[int][]string{
			8: {"Onboard RGB LED (WS2812)."},
			0: {"LP GPIO: usable by the low-power core and in deep sleep."},
			1: {"LP GPIO: usable by the low-power core and in deep sleep."},
			2: {"LP GPIO: usable by the low-power core and in deep sleep."},
			3: {"LP GPIO: usable by the low-power core and in deep sleep."},
			6: {"LP GPIO: usable by the low-power core and in deep sleep."},
			7: {"LP GPIO: usable by the low-power core and in deep sleep."},
		},
	}
	left := []string{"3V3", "RST", "IO4", "IO5", "IO6", "IO7", "IO0", "IO1", "IO8", "IO10", "IO11", "IO2", "IO3", "5V", "GND", "NC"}
	right := []string{"GND", "TX=16", "RX=17", "IO15", "IO23", "IO22", "IO21", "IO20", "IO19", "IO18", "IO9", "GND", "IO13", "IO12", "GND", "NC"}

	return BoardSpec{
		Board: ESP32C6DevKitC, Family: FamilyESP32,
		Name: "ESP32-C6-DevKitC-1", ShortName: "ESP32-C6 DevKitC-1", Chip: "ESP32-C6 (WROOM-1)",
		FlashKB: 8192, RAMKB: 512, CPUCores: 1, CPUArch: "RISC-V HP core + 20 MHz LP core", MaxClockMHz: 160,
		PWMChannels: 6, USBSupport: true, Wireless: "Wi-Fi 6 + Bluetooth 5 (LE) + 802.15.4 (Thread / Zigbee)",
		Pins:   chip.buildHeader(left, right),
		Layout: LayoutColumns, HeaderPins: 32,
		BoardWMM: 25.4, BoardLMM: 52, FirstPinMM: 8, TopEdge: "Antenna",
		SpecLine: "GPIO matrix: 2 UART, 1 SPI, 1 I2C, 6 LEDC PWM, 2 TWAI, USB-Serial-JTAG  |  ADC1 7 ch, no DAC or touch",
		DataNote: espDataNote + " SPI IO_MUX pins are not marked for this board.",
	}
}
