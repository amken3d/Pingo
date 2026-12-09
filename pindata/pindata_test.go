package pindata

import (
	"bufio"
	"fmt"
	"os"
	"regexp"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// ── Every board ──────────────────────────────────────────────────────

func TestPinTablesAreConsistent(t *testing.T) {
	known := map[string]bool{}
	for _, c := range AllCategories() {
		known[c] = true
	}
	for _, b := range AllBoards() {
		s := GetSpec(b)
		t.Run(s.ShortName, func(t *testing.T) {
			if s.Board != b {
				t.Errorf("spec.Board = %v, want %v", s.Board, b)
			}
			gpios := map[int]string{}
			for i, p := range s.Pins {
				if p.PhysicalPin != i+1 {
					t.Errorf("%s: physical pin %d at position %d", p.Label, p.PhysicalPin, i+1)
				}
				if !p.IsGPIO {
					if len(p.Functions) > 0 {
						t.Errorf("%s: not a GPIO but has functions %v", p.Label, p.Functions)
					}
					continue
				}
				if p.GPIO < 0 {
					t.Errorf("%s: GPIO pin with GPIO number %d", p.Label, p.GPIO)
				}
				if prev, ok := gpios[p.GPIO]; ok {
					t.Errorf("GPIO %d appears twice (%s and %s)", p.GPIO, prev, p.Label)
				}
				gpios[p.GPIO] = p.Label

				names := map[string]bool{}
				for _, f := range p.Functions {
					if f.Name == "" || !known[f.Category] {
						t.Errorf("%s: bad function %+v", p.Label, f)
					}
					if names[f.Name] {
						t.Errorf("%s: function %q listed twice", p.Label, f.Name)
					}
					names[f.Name] = true
				}
				checkADC(t, p)
			}
		})
	}
}

// checkADC: a pin with an ADC channel number must offer an ADC function.
func checkADC(t *testing.T, p Pin) {
	t.Helper()
	if p.ADCChannel < 0 {
		return
	}
	for _, f := range p.Functions {
		if f.Category == "ADC" {
			return
		}
	}
	t.Errorf("%s: ADCChannel %d but no ADC function", p.Label, p.ADCChannel)
}

// ── Raspberry Pi: checked against the Pico SDK ───────────────────────

// rpChipOf says which die a board uses, i.e. which reference table applies.
func rpChipOf(b Board) string {
	switch b {
	case Pico, PicoW, RP2040Chip:
		return "rp2040"
	}
	return "rp2350"
}

// loadFuncsel reads testdata/<chip>_funcsel.txt (see funcsel.sh): the
// SPI, UART, I2C and PWM functions each GPIO can select, per the SDK.
func loadFuncsel(t *testing.T, chip string) map[int][]string {
	t.Helper()
	f, err := os.Open("testdata/" + chip + "_funcsel.txt")
	if err != nil {
		t.Fatal(err)
	}
	defer f.Close()
	out := map[int][]string{}
	sc := bufio.NewScanner(f)
	for sc.Scan() {
		line := sc.Text()
		if line == "" || strings.HasPrefix(line, "#") {
			continue
		}
		gpio, name, _ := strings.Cut(line, " ")
		n, err := strconv.Atoi(gpio)
		if err != nil {
			t.Fatalf("bad line %q", line)
		}
		out[n] = append(out[n], name)
	}
	if err := sc.Err(); err != nil {
		t.Fatal(err)
	}
	return out
}

var (
	reSPI  = regexp.MustCompile(`^SPI(\d) (RX|CSn|SCK|TX)$`)
	reBus  = regexp.MustCompile(`^(I2C|UART)(\d) (\w+)$`)
	rePWM  = regexp.MustCompile(`^PWM(\d+) ([AB])$`)
	sdkSPI = map[string]string{"RX": "RX", "CSn": "SS_N", "SCK": "SCLK", "TX": "TX"}
)

// sdkName converts a Pingo function name to the SDK's FUNCSEL name
// ("SPI0 CSn" → "SPI0_SS_N", "PWM3 A" → "PWM_A_3").
func sdkName(f Function) (string, bool) {
	if m := reSPI.FindStringSubmatch(f.Name); m != nil {
		return "SPI" + m[1] + "_" + sdkSPI[m[2]], true
	}
	if m := reBus.FindStringSubmatch(f.Name); m != nil {
		return m[1] + m[2] + "_" + m[3], true
	}
	if m := rePWM.FindStringSubmatch(f.Name); m != nil {
		return "PWM_" + m[2] + "_" + m[1], true
	}
	return "", false
}

func TestRPFunctionsMatchPicoSDK(t *testing.T) {
	ref := map[string]map[int][]string{
		"rp2040": loadFuncsel(t, "rp2040"),
		"rp2350": loadFuncsel(t, "rp2350"),
	}
	for _, b := range AllBoards() {
		s := GetSpec(b)
		if s.Family != FamilyRP {
			continue
		}
		t.Run(s.ShortName, func(t *testing.T) {
			for _, p := range GPIOPins(s) {
				var got []string
				for _, f := range p.Functions {
					switch f.Category {
					case "SPI", "UART", "I2C", "PWM":
						n, ok := sdkName(f)
						if !ok {
							t.Errorf("%s: unrecognised function name %q", p.Label, f.Name)
						}
						got = append(got, n)
					}
				}
				want := slices.Clone(ref[rpChipOf(b)][p.GPIO])
				slices.Sort(got)
				slices.Sort(want)
				if !slices.Equal(got, want) {
					t.Errorf("%s: functions %v, SDK says %v", p.Label, got, want)
				}
				if p.PWMSlice >= 0 {
					pwm := fmt.Sprintf("PWM_%s_%d", p.PWMChannel, p.PWMSlice)
					if !slices.Contains(want, pwm) {
						t.Errorf("%s: PWMSlice/PWMChannel give %s, SDK says %v", p.Label, pwm, want)
					}
				}
			}
		})
	}
}

// TestRPADCPins: the RP2040 and RP2350A have ADC0–3 on GPIO26–29; the
// RP2350B has ADC0–7 on GPIO40–47 instead (SDK ADC_BASE_PIN).
func TestRPADCPins(t *testing.T) {
	for _, b := range AllBoards() {
		s := GetSpec(b)
		if s.Family != FamilyRP {
			continue
		}
		base, n := 26, 4
		if b == RP2350BChip {
			base, n = 40, 8
		}
		for _, p := range GPIOPins(s) {
			want := -1
			if p.GPIO >= base && p.GPIO < base+n {
				want = p.GPIO - base
			}
			var fn []string
			for _, f := range p.Functions {
				if f.Category == "ADC" {
					fn = append(fn, f.Name)
				}
			}
			wantFn := []string(nil)
			if want >= 0 {
				wantFn = []string{"ADC" + strconv.Itoa(want)}
			}
			if p.ADCChannel != want || !slices.Equal(fn, wantFn) {
				t.Errorf("%s %s: ADCChannel %d, functions %v; want %d, %v",
					s.ShortName, p.Label, p.ADCChannel, fn, want, wantFn)
			}
		}
	}
}

// ── ESP32 ────────────────────────────────────────────────────────────

// espRef holds facts from Espressif's documentation for each dev kit's
// chip: GPIOs that exist and GPIOs without an output driver (ESP-IDF
// soc_caps.h, SOC_GPIO_VALID_GPIO_MASK / SOC_GPIO_VALID_OUTPUT_GPIO_MASK)
// and strapping pins (each chip's datasheet, "Strapping Pins").
var espRef = map[Board]struct {
	pinCount  int
	missing   []int
	inputOnly []int
	strapping []int
}{
	ESP32DevKitC:   {40, []int{24, 28, 29, 30, 31}, []int{34, 35, 36, 37, 38, 39}, []int{0, 2, 5, 12, 15}},
	ESP32S3DevKitC: {49, []int{22, 23, 24, 25}, nil, []int{0, 3, 45, 46}},
	ESP32C3DevKitM: {22, nil, nil, []int{2, 8, 9}},
	ESP32C6DevKitC: {31, nil, nil, []int{4, 5, 8, 9, 15}},
}

// outputFn matches functions that need the pin to drive a signal.
var outputFn = regexp.MustCompile(`TX|MOSI|SCK|CLK|CS|SDA|SCL|PWM|LEDC|DAC|OUT`)

func hasWarning(p Pin, substr string) bool {
	for _, w := range p.Warnings {
		if strings.Contains(strings.ToLower(w), substr) {
			return true
		}
	}
	return false
}

func TestESP32PinFacts(t *testing.T) {
	for _, b := range AllBoards() {
		s := GetSpec(b)
		if s.Family != FamilyESP32 {
			continue
		}
		ref, ok := espRef[b]
		if !ok {
			t.Errorf("%s: no reference data in espRef", s.ShortName)
			continue
		}
		t.Run(s.ShortName, func(t *testing.T) {
			for _, p := range GPIOPins(s) {
				if p.GPIO >= ref.pinCount || slices.Contains(ref.missing, p.GPIO) {
					t.Errorf("%s: GPIO%d does not exist on %s", p.Label, p.GPIO, s.Chip)
				}
				inputOnly := slices.Contains(ref.inputOnly, p.GPIO)
				if hasWarning(p, "input only") != inputOnly {
					t.Errorf("%s: input-only warning = %v, want %v", p.Label, !inputOnly, inputOnly)
				}
				if inputOnly {
					for _, f := range p.Functions {
						if outputFn.MatchString(f.Name) {
							t.Errorf("%s: input-only pin offers output function %q", p.Label, f.Name)
						}
					}
				}
				strap := slices.Contains(ref.strapping, p.GPIO)
				if hasWarning(p, "strapping") != strap {
					t.Errorf("%s: strapping warning = %v, want %v", p.Label, !strap, strap)
				}
			}
		})
	}
}
