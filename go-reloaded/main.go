package main

import (
	"fmt"
	"goreloaded/engine"
	"os"
)

func main() {
    if err := run(os.Args); err != nil {
        fmt.Println(err.Error())
        os.Exit(1)
    }
}

func run(args []string) error {
    if err := engine.ValidateArgs(args); err != nil {
        return err
    }

    inputPath := args[1]
    outputPath := args[2]

    content, err := engine.ReadInput(inputPath)
    if err != nil {
        return err
    }

    processed := engine.Process(string(content))

    return engine.WriteOutput(outputPath, []byte(processed))
}
