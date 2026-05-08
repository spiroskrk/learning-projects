package cli

import (
	"errors"
	"fmt"
)

func RunArgumentMode(args []string) (string, string, error) {
	if len(args) < 2 {
		return "", "", errors.New("missing string argument")
	}

	if len(args) > 3 {
		return "", "", errors.New("only two arguments are allowed")
	}

	text := args[1]

	if text == "" {
		return "", "", errors.New("empty string is not valid")
	}

	bannerPath := "banners/standard.txt"

	if len(args) == 3 {
		var err error
		bannerPath, err = normalizeBannerArg(args[2])
		if err != nil {
			return "", "", err
		}
	}

	return text, bannerPath, nil
}

func normalizeBannerArg(banner string) (string, error) {
	switch banner {
	case "standard", "standard.txt":
		return "banners/standard.txt", nil
	case "shadow", "shadow.txt":
		return "banners/shadow.txt", nil
	case "thinkertoy", "thinkertoy.txt":
		return "banners/thinkertoy.txt", nil
	default:
		return "", fmt.Errorf("invalid banner file: %s", banner)
	}
}
