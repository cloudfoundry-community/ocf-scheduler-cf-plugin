package commands

import (
	"errors"
	"fmt"
	"io"
	"os"
	"strings"
	"unicode"

	scheduler "github.com/cloudfoundry-community/ocf-scheduler/core"

	"github.com/cloudfoundry-community/ocf-scheduler-cf-plugin/client"
)

// renderFindings prints the errors, and the expression once with a caret under
// every value the scheduler located.
func renderFindings(w io.Writer, expression string, findings []scheduler.Finding) {
	marked := make([]bool, len(expression)+1) // one more for something missing at the end
	last := -1                                // the last located finding; the expression follows it
	for i, f := range findings {
		if f.Offset == nil || *f.Offset < 0 || *f.Offset > len(expression) {
			continue
		}
		last = i
		for at := *f.Offset; at < min(*f.Offset+max(1, len(f.Value)), len(marked)); at++ {
			marked[at] = true
		}
	}
	for i, f := range findings {
		fmt.Fprintln(w, f.Message)
		if i == last {
			fmt.Fprintln(w, "  "+strings.Map(oneSpace, expression))
			fmt.Fprintln(w, "  "+carets(expression, marked))
		}
	}
}

// oneSpace turns a tab or newline, which also separates fields, into one column.
func oneSpace(r rune) rune {
	if unicode.IsSpace(r) {
		return ' '
	}
	return r
}

// carets returns the line that goes under expression. Offsets count bytes; the
// line has one column for each character.
func carets(expression string, marked []bool) string {
	var b strings.Builder
	for at := range expression + " " {
		if marked[at] {
			b.WriteByte('^')
		} else {
			b.WriteByte(' ')
		}
	}
	return strings.TrimRight(b.String(), " ")
}

// printRejection shows why the scheduler refused a schedule.
func printRejection(err error, expression string) {
	var rejected *client.RejectedError
	if errors.As(err, &rejected) && len(rejected.Findings.Errors) > 0 {
		renderFindings(os.Stdout, expression, rejected.Findings.Errors)
		return
	}
	fmt.Println(err.Error())
}
