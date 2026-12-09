package pindata

// ── Full QFN package pinouts ─────────────────────────────────────────
// These match the physical pin ordering from the RP2040 and RP2350
// datasheets. All pins are included: GPIO, power, ground, and special.
// QFN pin numbering: top (L→R), right (T→B), bottom (R→L), left (B→T).

// buildRP2040QFN56 returns all 56 pins of the RP2040 QFN-56 package.
func buildRP2040QFN56() []Pin {
	io := rp2040IO
	pins := []Pin{
		// ── Top side (pins 1–14, left → right) ──
		power("IOVDD"), // 1
		rpGPIO(0, io),  // 2
		rpGPIO(1, io),  // 3
		rpGPIO(2, io),  // 4
		rpGPIO(3, io),  // 5
		rpGPIO(4, io),  // 6
		rpGPIO(5, io),  // 7
		rpGPIO(6, io),  // 8
		rpGPIO(7, io),  // 9
		power("IOVDD"), // 10
		rpGPIO(8, io),  // 11
		rpGPIO(9, io),  // 12
		rpGPIO(10, io), // 13
		rpGPIO(11, io), // 14

		// ── Right side (pins 15–28, top → bottom) ──
		rpGPIO(12, io),    // 15
		rpGPIO(13, io),    // 16
		rpGPIO(14, io),    // 17
		rpGPIO(15, io),    // 18
		special("TESTEN"), // 19
		special("XIN"),    // 20
		special("XOUT"),   // 21
		power("IOVDD"),    // 22
		power("DVDD"),     // 23
		special("SWCLK"),  // 24
		special("SWD"),    // 25
		special("RUN"),    // 26
		rpGPIO(16, io),    // 27
		rpGPIO(17, io),    // 28

		// ── Bottom side (pins 29–42, right → left) ──
		rpGPIO(18, io), // 29
		rpGPIO(19, io), // 30
		rpGPIO(20, io), // 31
		rpGPIO(21, io), // 32
		rpGPIO(22, io), // 33
		rpGPIO(23, io), // 34
		rpGPIO(24, io), // 35
		rpGPIO(25, io), // 36
		power("IOVDD"), // 37
		rpGPIO(26, io), // 38
		rpGPIO(27, io), // 39
		rpGPIO(28, io), // 40
		rpGPIO(29, io), // 41
		power("IOVDD"), // 42

		// ── Left side (pins 43–56, bottom → top) ──
		power("ADC_AVDD"),   // 43
		power("VREG_VIN"),   // 44
		power("VREG_VOUT"),  // 45
		special("USB_DM"),   // 46
		special("USB_DP"),   // 47
		power("USB_VDD"),    // 48
		power("IOVDD"),      // 49
		power("DVDD"),       // 50
		special("QSPI_SD3"), // 51
		special("QSPI_SCK"), // 52
		special("QSPI_SD0"), // 53
		special("QSPI_SD2"), // 54
		special("QSPI_SD1"), // 55
		special("QSPI_SS"),  // 56
	}
	for i := range pins {
		pins[i].PhysicalPin = i + 1
	}
	return pins
}

// buildRP2350AQFN60 returns all 60 pins of the RP2350A QFN-60 package.
func buildRP2350AQFN60() []Pin {
	io := rp2350aIO
	pins := []Pin{
		// ── Top side (pins 1–15, left → right) ──
		power("IOVDD"), // 1
		rpGPIO(0, io),  // 2
		rpGPIO(1, io),  // 3
		rpGPIO(2, io),  // 4
		rpGPIO(3, io),  // 5
		rpGPIO(4, io),  // 6
		rpGPIO(5, io),  // 7
		rpGPIO(6, io),  // 8
		rpGPIO(7, io),  // 9
		power("IOVDD"), // 10
		power("DVDD"),  // 11
		rpGPIO(8, io),  // 12
		rpGPIO(9, io),  // 13
		rpGPIO(10, io), // 14
		rpGPIO(11, io), // 15

		// ── Right side (pins 16–30, top → bottom) ──
		rpGPIO(12, io),    // 16
		rpGPIO(13, io),    // 17
		rpGPIO(14, io),    // 18
		rpGPIO(15, io),    // 19
		special("TESTEN"), // 20
		special("XIN"),    // 21
		special("XOUT"),   // 22
		power("IOVDD"),    // 23
		power("DVDD"),     // 24
		special("SWCLK"),  // 25
		special("SWDIO"),  // 26
		special("RUN"),    // 27
		rpGPIO(16, io),    // 28
		rpGPIO(17, io),    // 29
		rpGPIO(18, io),    // 30

		// ── Bottom side (pins 31–45, right → left) ──
		rpGPIO(19, io),    // 31
		rpGPIO(20, io),    // 32
		rpGPIO(21, io),    // 33
		rpGPIO(22, io),    // 34
		rpGPIO(23, io),    // 35
		rpGPIO(24, io),    // 36
		rpGPIO(25, io),    // 37
		power("IOVDD"),    // 38
		rpGPIO(26, io),    // 39
		rpGPIO(27, io),    // 40
		rpGPIO(28, io),    // 41
		rpGPIO(29, io),    // 42
		power("IOVDD"),    // 43
		power("ADC_AVDD"), // 44
		power("VREG_VIN"), // 45

		// ── Left side (pins 46–60, bottom → top) ──
		power("VREG_VOUT"),  // 46
		special("USB_DM"),   // 47
		special("USB_DP"),   // 48
		power("USB_VDD"),    // 49
		power("IOVDD"),      // 50
		power("DVDD"),       // 51
		special("QSPI_SD3"), // 52
		special("QSPI_SCK"), // 53
		special("QSPI_SD0"), // 54
		special("QSPI_SD2"), // 55
		special("QSPI_SD1"), // 56
		special("QSPI_SS"),  // 57
		power("IOVDD"),      // 58
		power("DVDD"),       // 59
		power("IOVDD"),      // 60
	}
	for i := range pins {
		pins[i].PhysicalPin = i + 1
	}
	return pins
}

// buildRP2350BQFN80 returns all 80 pins of the RP2350B QFN-80 package.
func buildRP2350BQFN80() []Pin {
	io := rp2350bIO
	pins := []Pin{
		// ── Top side (pins 1–20, left → right) ──
		power("IOVDD"), // 1
		rpGPIO(0, io),  // 2
		rpGPIO(1, io),  // 3
		rpGPIO(2, io),  // 4
		rpGPIO(3, io),  // 5
		rpGPIO(4, io),  // 6
		rpGPIO(5, io),  // 7
		rpGPIO(6, io),  // 8
		rpGPIO(7, io),  // 9
		power("IOVDD"), // 10
		power("DVDD"),  // 11
		rpGPIO(8, io),  // 12
		rpGPIO(9, io),  // 13
		rpGPIO(10, io), // 14
		rpGPIO(11, io), // 15
		rpGPIO(12, io), // 16
		rpGPIO(13, io), // 17
		rpGPIO(14, io), // 18
		rpGPIO(15, io), // 19
		power("IOVDD"), // 20

		// ── Right side (pins 21–40, top → bottom) ──
		rpGPIO(16, io),    // 21
		rpGPIO(17, io),    // 22
		rpGPIO(18, io),    // 23
		rpGPIO(19, io),    // 24
		special("TESTEN"), // 25
		special("XIN"),    // 26
		special("XOUT"),   // 27
		power("IOVDD"),    // 28
		power("DVDD"),     // 29
		special("SWCLK"),  // 30
		special("SWDIO"),  // 31
		special("RUN"),    // 32
		rpGPIO(20, io),    // 33
		rpGPIO(21, io),    // 34
		rpGPIO(22, io),    // 35
		rpGPIO(23, io),    // 36
		rpGPIO(24, io),    // 37
		rpGPIO(25, io),    // 38
		rpGPIO(26, io),    // 39
		rpGPIO(27, io),    // 40

		// ── Bottom side (pins 41–60, right → left) ──
		rpGPIO(28, io), // 41
		rpGPIO(29, io), // 42
		rpGPIO(30, io), // 43
		rpGPIO(31, io), // 44
		rpGPIO(32, io), // 45
		rpGPIO(33, io), // 46
		rpGPIO(34, io), // 47
		rpGPIO(35, io), // 48
		power("IOVDD"), // 49
		rpGPIO(36, io), // 50
		rpGPIO(37, io), // 51
		rpGPIO(38, io), // 52
		rpGPIO(39, io), // 53
		rpGPIO(40, io), // 54
		rpGPIO(41, io), // 55
		rpGPIO(42, io), // 56
		rpGPIO(43, io), // 57
		power("IOVDD"), // 58
		rpGPIO(44, io), // 59
		rpGPIO(45, io), // 60

		// ── Left side (pins 61–80, bottom → top) ──
		rpGPIO(46, io),      // 61
		rpGPIO(47, io),      // 62
		power("IOVDD"),      // 63
		power("ADC_AVDD"),   // 64
		power("VREG_VIN"),   // 65
		power("VREG_VOUT"),  // 66
		special("USB_DM"),   // 67
		special("USB_DP"),   // 68
		power("USB_VDD"),    // 69
		power("IOVDD"),      // 70
		power("DVDD"),       // 71
		special("QSPI_SD3"), // 72
		special("QSPI_SCK"), // 73
		special("QSPI_SD0"), // 74
		special("QSPI_SD2"), // 75
		special("QSPI_SD1"), // 76
		special("QSPI_SS"),  // 77
		power("IOVDD"),      // 78
		power("DVDD"),       // 79
		power("IOVDD"),      // 80
	}
	for i := range pins {
		pins[i].PhysicalPin = i + 1
	}
	return pins
}

// rpIO describes how one RP die maps functions onto its GPIOs.
type rpIO struct {
	uartAux bool // RP2350: UART TX/RX also on the CTS/RTS pins (function 11)
	adcBase int  // first GPIO wired to the ADC (channel 0)
	adcN    int  // number of ADC input pins
}

var (
	rp2040IO  = rpIO{adcBase: 26, adcN: 4}
	rp2350aIO = rpIO{uartAux: true, adcBase: 26, adcN: 4}
	rp2350bIO = rpIO{uartAux: true, adcBase: 40, adcN: 8}
)

// rpGPIO builds a single GPIO pin with all peripheral functions
// computed from the GPIO number and the die. The rules follow the
// GPIO function table in the RP2040/RP2350 datasheets; pindata_test.go
// checks them against the Pico SDK's IO_BANK0 register header.
//
//	SPI:  bus = (gpio/8) % 2, role cycles [RX, CSn, SCK, TX] on gpio % 4
//	I2C:  bus = (gpio/2) % 2, SDA on even GPIOs, SCL on odd
//	UART: bus pattern [0,1,1,0] per group of 4 GPIOs, roles
//	      [TX, RX, CTS, RTS]; the RP2350 also offers TX on the CTS pin
//	      and RX on the RTS pin
//	PWM:  GPIO0–31 use slices 0–7 ((gpio/2) % 8), GPIO32–47 slices 8–11;
//	      channel A on even GPIOs, B on odd
//	ADC:  GPIO26–29 = ADC0–3 (RP2040, RP2350A); GPIO40–47 = ADC0–7 (RP2350B)
func rpGPIO(num int, io rpIO) Pin {
	gpioF := Function{Name: "GPIO", Category: "GPIO"}
	pio := Function{Name: "PIO", Category: "PIO"}

	funcs := []Function{gpioF}

	// SPI
	spiBus := (num / 8) % 2
	spiRoles := [4]string{"RX", "CSn", "SCK", "TX"}
	funcs = append(funcs, Function{
		Name:     "SPI" + itoa(spiBus) + " " + spiRoles[num%4],
		Category: "SPI",
	})

	// I2C
	i2cBus := (num / 2) % 2
	i2cPin := "SDA"
	if num%2 == 1 {
		i2cPin = "SCL"
	}
	funcs = append(funcs, Function{
		Name:     "I2C" + itoa(i2cBus) + " " + i2cPin,
		Category: "I2C",
	})

	// UART
	uartBus := itoa([4]int{0, 1, 1, 0}[(num/4)%4])
	uartRoles := [4]string{"TX", "RX", "CTS", "RTS"}
	funcs = append(funcs, Function{Name: "UART" + uartBus + " " + uartRoles[num%4], Category: "UART"})
	if io.uartAux && num%4 >= 2 {
		funcs = append(funcs, Function{Name: "UART" + uartBus + " " + uartRoles[num%4-2], Category: "UART"})
	}

	// PWM
	pwmSlice := (num / 2) % 8
	if num >= 32 {
		pwmSlice = 8 + ((num-32)/2)%4
	}
	pwmCh := "A"
	if num%2 == 1 {
		pwmCh = "B"
	}
	funcs = append(funcs, Function{
		Name:     "PWM" + itoa(pwmSlice) + " " + pwmCh,
		Category: "PWM",
	})

	funcs = append(funcs, pio)

	// ADC
	adcCh := -1
	if num >= io.adcBase && num < io.adcBase+io.adcN {
		adcCh = num - io.adcBase
		funcs = append(funcs, Function{
			Name:     "ADC" + itoa(adcCh),
			Category: "ADC",
		})
	}

	return Pin{
		Label:      "GP" + itoa(num),
		GPIO:       num,
		IsGPIO:     true,
		Functions:  funcs,
		ADCChannel: adcCh,
		PWMSlice:   pwmSlice,
		PWMChannel: pwmCh,
	}
}
