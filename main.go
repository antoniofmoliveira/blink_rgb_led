package main

import (
	"machine"
	"time"
)

var (
	redPin   = machine.D9
	greenPin = machine.D10
	bluePin  = machine.D11
)

func main() {
	bluePin.Configure(machine.PinConfig{Mode: machine.PinOutput})
	greenPin.Configure(machine.PinConfig{Mode: machine.PinOutput})
	redPin.Configure(machine.PinConfig{Mode: machine.PinOutput})
	LedOff()

	uart := machine.UART0
	uart.Configure(machine.UARTConfig{
		BaudRate: 9600,
		TX:       machine.UART_TX_PIN,
		RX:       machine.UART_RX_PIN,
	})

	// for _ = range 2 {
	// 	Red()
	// 	Green()
	// 	Blue()
	// 	White()
	// 	Magenta()
	// 	Yellow()
	// 	Cyan()
	// }

	var b []byte = make([]byte, 1)

	for {
		_, err := uart.Read(b)
		if err != nil {
			panic(err)
		}

		if b[0] >= '0' && b[0] <= '7' {
			print(string(b))
		}

		switch b[0] {
		case '0':
			LedOff()
		case '1':
			Red()
		case '2':
			Green()
		case '3':
			Blue()
		case '4':
			White()
		case '5':
			Magenta()
		case '6':
			Yellow()
		case '7':
			Cyan()
		}
	}
}

func Cyan() {
	greenPin.High()
	bluePin.High()
	LedOff()
}

func Yellow() {
	redPin.High()
	greenPin.High()
	LedOff()
}

func Magenta() {
	redPin.High()
	bluePin.High()
	LedOff()
}

func White() {
	redPin.High()
	greenPin.High()
	bluePin.High()
	LedOff()
}

func Blue() {
	bluePin.High()
	LedOff()
}

func Green() {
	greenPin.High()
	LedOff()
}

func Red() {
	redPin.High()
	LedOff()
}

func LedOff() {
	time.Sleep(time.Second)
	redPin.Low()
	greenPin.Low()
	bluePin.Low()
	time.Sleep(time.Second)
}
