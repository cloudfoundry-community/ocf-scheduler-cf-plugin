package commands

import (
	"bytes"
	"testing"

	scheduler "github.com/cloudfoundry-community/ocf-scheduler/core"
)

func TestRenderFindings(t *testing.T) {
	off := 12
	var b bytes.Buffer
	renderFindings(&b, "0 0 * * MON-FUN", []scheduler.Finding{
		{Code: "parse_error", Message: "day-of-week field value FUN is not a number or name (valid: 0-7)", Value: "FUN", Offset: &off},
		{Code: "never_fires", Message: "this schedule never runs"},
	})
	want := "day-of-week field value FUN is not a number or name (valid: 0-7)\n  0 0 * * MON-FUN\n              ^^^\nthis schedule never runs\n"
	if b.String() != want {
		t.Errorf("got\n%q\nwant\n%q", b.String(), want)
	}
}

func TestRenderFindingsMarksEveryMistakeOnce(t *testing.T) {
	at := func(message, value string, offset int) scheduler.Finding {
		return scheduler.Finding{Code: "parse_error", Message: message, Value: value, Offset: &offset}
	}
	for name, tc := range map[string]struct {
		expression string
		findings   []scheduler.Finding
		want       string
	}{
		"three mistakes": {"60 * 32 13 *",
			[]scheduler.Finding{at("minute", "60", 0), at("day", "32", 5), at("month", "13", 8)},
			"minute\nday\nmonth\n  60 * 32 13 *\n  ^^   ^^ ^^\n"},
		"letters longer than a byte": {"60 * * MÄR MÖN",
			[]scheduler.Finding{at("minute", "60", 0), at("month", "MÄR", 7), at("weekday", "MÖN", 12)},
			"minute\nmonth\nweekday\n  60 * * MÄR MÖN\n  ^^     ^^^ ^^^\n"},
		"something missing at the end": {"* * *",
			[]scheduler.Finding{at("found 3 fields", "", 5)},
			"found 3 fields\n  * * *\n       ^\n"},
		"tabs and newlines between the fields": {"60\t*\n32 13 *",
			[]scheduler.Finding{at("minute", "60", 0), at("day", "32", 5)},
			"minute\nday\n  60 * 32 13 *\n  ^^   ^^\n"},
		"a value longer than the expression": {"* * *",
			[]scheduler.Finding{at("odd", "xxxx", 5)},
			"odd\n  * * *\n       ^\n"},
		"no position": {"0 0 30 2 *",
			[]scheduler.Finding{{Message: "this schedule never runs"}},
			"this schedule never runs\n"},
		"a position outside the expression": {"* * *",
			[]scheduler.Finding{at("odd", "x", 9), at("odder", "x", -1)},
			"odd\nodder\n"},
	} {
		var b bytes.Buffer
		renderFindings(&b, tc.expression, tc.findings)
		if b.String() != tc.want {
			t.Errorf("%s: got\n%s\nwant\n%s", name, b.String(), tc.want)
		}
	}
}
