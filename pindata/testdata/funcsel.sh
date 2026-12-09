#!/bin/sh
# Regenerates rp2040_funcsel.txt and rp2350_funcsel.txt, the reference
# tables pindata_test.go checks the RP pin data against. They list every
# SPI, UART, I2C and PWM function each GPIO can select, taken from the
# IO_BANK0 register header of the Raspberry Pi Pico SDK.
#
#   sh pindata/testdata/funcsel.sh ~/.pico-sdk/sdk/2.2.0
set -eu
sdk=$1
here=$(dirname "$0")
for chip in rp2040 rp2350; do
	hdr=$sdk/src/$chip/hardware_regs/include/hardware/regs/io_bank0.h
	{
		echo "# GPIO function  (from $(basename "$sdk") src/$chip/.../regs/io_bank0.h)"
		grep -oE 'IO_BANK0_GPIO[0-9]+_CTRL_FUNCSEL_VALUE_[A-Z0-9_]+' "$hdr" |
			sed -E 's/IO_BANK0_GPIO([0-9]+)_CTRL_FUNCSEL_VALUE_/\1 /' |
			grep -E ' (SPI|UART|I2C|PWM)' | sort -n -k1,1 -k2,2 | uniq
	} >"$here/${chip}_funcsel.txt"
done
