package cli

func PickMode(args []string) (string, string, bool, error) {
	if len(args) == 1 {
		return RunInteractive()
	}

	text, bannerPath, err := RunArgumentMode(args)
	return text, bannerPath, false, err
}
