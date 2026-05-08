package cli

import (
	"bufio"
	"fmt"
	"io"
	"os"
	"strings"
)

func printBannerMenu(out io.Writer) {
	fmt.Fprintln(out, "Choose the number of the desired banner:")
	fmt.Fprintln(out, "1. standard")
	fmt.Fprintln(out, "2. shadow")
	fmt.Fprintln(out, "3. thinkertoy")
}

func RunInteractive() (string, string, bool, error) {
	return runInteractive(os.Stdin, os.Stdout)
}

func runInteractive(in io.Reader, out io.Writer) (string, string, bool, error) {
	reader := bufio.NewReader(in)

	var text string

	for {
		fmt.Fprint(out, "Enter your text (or type '/exit' to quit): ")

		input, err := reader.ReadString('\n')
		if err != nil {
			return "", "", true, err
		}

		text = strings.TrimRight(input, "\r\n")

		if text == "" {
			fmt.Fprintln(out, "No valid string input")
			continue
		}

		if text == "/exit" {
			return "", "", true, nil
		}

		break
	}

	printBannerMenu(out)

	var bannerPath string

	for {
		fmt.Fprint(out, "Enter 1, 2 or 3 (/exit to quit): ")

		input, err := reader.ReadString('\n')
		if err != nil {
			return "", "", true, err
		}

		input = strings.TrimSpace(input)

		switch input {
		case "1":
			bannerPath = "banners/standard.txt"
		case "2":
			bannerPath = "banners/shadow.txt"
		case "3":
			bannerPath = "banners/thinkertoy.txt"
		case "/exit":
			return "", "", true, nil
		default:
			fmt.Fprintln(out, "Invalid banner choice")
			continue
		}

		break
	}

	return text, bannerPath, false, nil
}
