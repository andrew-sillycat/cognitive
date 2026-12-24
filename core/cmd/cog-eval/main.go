// Command cog-eval executes business acceptance suites against isolated stores.
package main

import (
	"context"
	"encoding/json"
	"flag"
	"fmt"
	"os"
	"os/signal"
	"strings"

	"dintal.io/harvest/aip/eval"
)

func main() { os.Exit(run()) }
func run() int {
	f := flag.NewFlagSet("cog-eval run", flag.ContinueOnError)
	suite := f.String("suite", "", "file or directory of pinned YAML suites")
	group := f.String("group", "preview,commit", "comma-separated execution groups")
	required := f.String("require", "", "comma-separated group:id pairs required for selected groups")
	dest := f.String("json-out", "", "write a private JSON receipt to a new file")
	if len(os.Args) < 2 || os.Args[1] != "run" || f.Parse(os.Args[2:]) != nil || f.NArg() != 0 || *suite == "" {
		f.Usage()
		return 2
	}
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt)
	defer stop()
	var cases []string
	if *required != "" {
		cases = strings.Split(*required, ",")
	}
	report := eval.Run(ctx, *suite, *group, cases...)
	data, err := json.MarshalIndent(report, "", "  ")
	if err != nil {
		fmt.Fprintln(os.Stderr, err)
		return 1
	}
	data = append(data, '\n')
	if _, err = os.Stdout.Write(data); err != nil {
		return 1
	}
	if *dest != "" {
		file, e := os.OpenFile(*dest, os.O_WRONLY|os.O_CREATE|os.O_EXCL, 0600)
		if e != nil {
			fmt.Fprintln(os.Stderr, e)
			return 1
		}
		_, err = file.Write(data)
		closeErr := file.Close()
		if err != nil || closeErr != nil {
			fmt.Fprintln(os.Stderr, err, closeErr)
			return 1
		}
	}
	if !report.OK() {
		return 1
	}
	return 0
}
