package main

import (
	"flag"
	"fmt"
	"github.com/RealAlexandreAI/json-repair"
	"os"
)

// 通过 ldflags 在构建时注入版本号
// go build -ldflags "-X main.version=x.x.x"
var version string

var (
	versionFlag bool
	helpFlag    bool
	file        string
	input       string
)

// init
//
//	@Description:
func init() {
	flag.BoolVar(&versionFlag, "v", false, "Print version details")
	flag.BoolVar(&helpFlag, "h", false, "Print help")
	flag.StringVar(&input, "i", "", "String input inline")
	flag.StringVar(&file, "f", "", "File path")
}

// printDefaults
//
//	@Description:
func printDefaults() {
	fmt.Println("Usage: jsonrepair <options>")
	fmt.Println("Options:")
	flag.VisitAll(func(flag *flag.Flag) {
		fmt.Println("\t-"+flag.Name, "\t", flag.Usage, "(Default "+flag.DefValue+")")
	})
}

// main
//
//	@Description:
func main() {
	out, err := cliInner()
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		os.Exit(1)
	}
	fmt.Print(out)
}

// cliInner
//
//	Description:
//	return string
func cliInner() (string, error) {
	flag.Parse()

	if versionFlag {
		if version == "" {
			version = "dev"
		}
		return fmt.Sprintf("Version: %s", version), nil
	} else if helpFlag {
		printDefaults()
		return "", nil
	}

	switch {
	case input != "":
		return jsonrepair.RepairJSON(input)
	case file != "":
		result, err := jsonrepair.RepairFile(file, jsonrepair.RepairOptions{})
		if err != nil {
			return "", fmt.Errorf("[json-repair] %w", err)
		}
		return result.JSON, nil
	default:
		return "", nil
	}
}
