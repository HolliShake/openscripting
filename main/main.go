package main

import (
	"flag"
	"fmt"
	"os"
	"unicode/utf8"
)

var programState State
var scriptFile string
var showHelp bool

type RGB struct {
	// R is the red channel used when emitting 24-bit terminal foreground colors.
	R int
	// G is the green channel used when emitting 24-bit terminal foreground colors.
	G int
	// B is the blue channel used when emitting 24-bit terminal foreground colors.
	B int
}

func gradientColor(t float64) RGB {
	stops := []RGB{
		{40, 50, 255},  // Royal blue
		{75, 55, 240},  // Indigo
		{30, 110, 255}, // Electric blue
		{0, 210, 255},  // Cyan
	}

	if t <= 0 {
		return stops[0]
	}

	if t >= 1 {
		return stops[len(stops)-1]
	}

	segments := len(stops) - 1
	position := t * float64(segments)
	index := int(position)
	local := position - float64(index)

	a := stops[index]
	b := stops[index+1]

	return RGB{
		R: int(float64(a.R) + local*float64(b.R-a.R)),
		G: int(float64(a.G) + local*float64(b.G-a.G)),
		B: int(float64(a.B) + local*float64(b.B-a.B)),
	}
}

func printGradientLogo() {
	logo := [...]string{
		" ██████╗ ██████╗ ███████╗███╗   ██╗███████╗ ██████╗██████╗ ██╗██████╗ ████████╗",
		"██╔═══██╗██╔══██╗██╔════╝████╗  ██║██╔════╝██╔════╝██╔══██╗██║██╔══██╗╚══██╔══╝",
		"██║   ██║██████╔╝█████╗  ██╔██╗ ██║███████╗██║     ██████╔╝██║██████╔╝   ██║",
		"██║   ██║██╔═══╝ ██╔══╝  ██║╚██╗██║╚════██║██║     ██╔══██╗██║██╔═══╝    ██║",
		"╚██████╔╝██║     ███████╗██║ ╚████║███████║╚██████╗██║  ██║██║██║        ██║",
		" ╚═════╝ ╚═╝     ╚══════╝╚═╝  ╚═══╝╚══════╝ ╚═════╝╚═╝  ╚═╝╚═╝╚═╝        ╚═╝",
	}

	fmt.Println()
	for _, line := range logo {
		width := utf8.RuneCountInString(line) - 1

		if width < 1 {
			width = 1
		}

		runeIndex := 0
		for _, ch := range line {
			t := float64(runeIndex) / float64(width)
			c := gradientColor(t)
			runeIndex++

			fmt.Printf(
				"\033[38;2;%d;%d;%dm%c",
				c.R, c.G, c.B, ch,
			)
		}

		fmt.Print("\033[0m\n")
	}
}

func writeStderr(format string, args ...any) {
	if _, err := fmt.Fprintf(os.Stderr, format, args...); err != nil {
		os.Exit(1)
	}
}

func main() {
	flag.StringVar(&scriptFile, "f", "", "path to the script file")
	flag.StringVar(&scriptFile, "file", "", "path to the script file")
	flag.BoolVar(&showHelp, "help", false, "print this help")

	flag.Usage = func() {
		printGradientLogo()

		fmt.Printf(
			"\033[1;97m%s\033[0m %s -f path/to/file.os\n\n",
			"Usage:",
			os.Args[0],
		)

		fmt.Printf("\033[1;97m%s\033[0m\n", "Options:")
		flag.PrintDefaults()
	}

	flag.Parse()

	if showHelp {
		flag.Usage()
		return
	}

	if scriptFile == "" {
		writeStderr("a script file is required; use -f or -file\n")
		flag.Usage()
		os.Exit(2)
	}

	data, err := os.ReadFile(scriptFile)
	if err != nil {
		writeStderr("error reading script: %v\n", err)
		os.Exit(1)
	}

	content := make([]rune, utf8.RuneCount(data))

	for index := 0; len(data) > 0; index++ {
		value, size := utf8.DecodeRune(data)
		content[index] = value
		data = data[size:]
	}

	state := &programState

	parser := NewParser(state, &File{
		Name:    scriptFile,
		Content: content,
	})

	program := Compile(parser)
	Run(state, program)
}
