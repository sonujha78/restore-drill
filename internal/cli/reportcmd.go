package cli

import (
	"encoding/json"
	"flag"
	"fmt"
	"io"
	"os"

	"github.com/sonujha78/restore-drill/internal/drill"
	"github.com/sonujha78/restore-drill/internal/exitcode"
	"github.com/sonujha78/restore-drill/internal/report"
)

func loadResult(path string) (*drill.Result, error) {
	b, err := os.ReadFile(path)
	if err != nil {
		return nil, err
	}
	var r drill.Result
	if err := json.Unmarshal(b, &r); err != nil {
		return nil, fmt.Errorf("not a drill result: %w", err)
	}
	if r.Version != drill.ResultVersion {
		return nil, fmt.Errorf("unsupported result version %d", r.Version)
	}
	return &r, nil
}

// reportCmd renders a recorded drill result as Markdown. It reads only files, so
// the same result (and --prev) always gives the same report.
func reportCmd(args []string, stdout, stderr io.Writer) int {
	fset := flag.NewFlagSet("report", flag.ContinueOnError)
	fset.SetOutput(stderr)
	res := fset.String("result", "", "recorded drill result JSON (required)")
	prev := fset.String("prev", "", "earlier drill result JSON for the trend")
	if err := fset.Parse(args); err != nil {
		return exitcode.ToolError
	}
	if *res == "" {
		fmt.Fprintln(stderr, "restore-drill: report needs --result FILE")
		return exitcode.ToolError
	}
	cur, err := loadResult(*res)
	if err != nil {
		fmt.Fprintf(stderr, "restore-drill: %v\n", err)
		return exitcode.ToolError
	}
	var p *drill.Result
	if *prev != "" {
		if p, err = loadResult(*prev); err != nil {
			fmt.Fprintf(stderr, "restore-drill: %v\n", err)
			return exitcode.ToolError
		}
	}
	stdout.Write(report.Render(cur, p))
	return exitcode.OK
}
