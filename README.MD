# Arduino Uno SMD - Blink RGB LED connected to an arduino uno smd and Golang

Blink RGB LED connected to an arduino uno smd and Golang.

Choose the color of LED.

* VS Code
* Golang 1.25.8
* TinyGo 0.40.1 [TinyGo](tinygo.org)
* TinyGo Toolkit for VS Code (amken.tinygo-toolkit)

## TinyGo Toolkit

* Connect board (arduino uno smd)
* View > Command Palette > TinyGo: Initialize TinyGo Project
* View > Command Palette > TinyGo: Configure Intellisense
* Project > Target (arduino uno)
* Project > Port (/dev/ttyUSB0)
* Project > Flash
* Project > Serial Monitor
* View > Command Palette > TinyGo: Stop Serial Monitor

## Choose the color of LED

With 'Serial Monitor' active, execute the following commands in the terminal:

```bash
echo "0" > /dev/ttyUSB0 // LED off
echo "1" > /dev/ttyUSB0 // LED red
echo "2" > /dev/ttyUSB0 // LED green
echo "3" > /dev/ttyUSB0 // LED blue
echo "4" > /dev/ttyUSB0 // LED white
echo "5" > /dev/ttyUSB0 // LED magenta
echo "6" > /dev/ttyUSB0 // LED yellow
echo "7" > /dev/ttyUSB0 // LED cyan
```

In Windows replace `> /dev/ttyUSB0` with `> COM3` (replace 3 with the correct number)
