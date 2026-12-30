package filter

import (
	"net/url"
	"slices"
	"testing"
	"time"

	"github.com/datakaveri/dx-common-go/platform/errors"
)

// endtime is the control-plane API name of the range end; endTime is an
// accepted alias.
func TestParseRangeEndNames(t *testing.T) {
	def := specForTest(t)
	named := MustNew(nil, NamedTime("requestedAt", "requested_at"))
	cases := map[string]struct {
		spec   Spec
		prefix string
		end    string
	}{
		"default endtime": {def, "", "endtime"},
		"default endTime": {def, "", "endTime"},
		"named endtime":   {named, "requestedAt_", "endtime"},
		"named endTime":   {named, "requestedAt_", "endTime"},
	}
	want := time.Date(2026, 12, 29, 23, 59, 59, 0, time.UTC)
	for name, c := range cases {
		t.Run(name, func(t *testing.T) {
			q := values(c.prefix+"timerel", "between", c.prefix+"time", "2026-12-29T00:00:00", c.prefix+c.end, "2026-12-29T23:59:59")
			for param := range q {
				if !slices.Contains(c.spec.Names(), param) {
					t.Errorf("Names() lacks %q, so the transport would refuse it", param)
				}
			}
			req, err := c.spec.Parse(q)
			if err != nil {
				t.Fatalf("Parse: %v", err)
			}
			if got := req.Times(); len(got) != 1 || !got[0].To.Equal(want) {
				t.Fatalf("times = %+v, want one range ending %v", got, want)
			}
		})
	}
}

func TestParseRejectsTwoRangeEnds(t *testing.T) {
	s := specForTest(t)
	q := url.Values{
		"timerel": {"between"}, "time": {"2026-01-01T00:00:00Z"},
		"endtime": {"2026-02-01T00:00:00Z"}, "endTime": {"2026-03-01T00:00:00Z"},
	}
	if _, err := s.Parse(q); !errors.IsValidation(err) {
		t.Fatalf("Parse err = %v, want a validation error", err)
	}
}

func TestParseEndtimeAloneIsRejected(t *testing.T) {
	s := specForTest(t)
	if _, err := s.Parse(values("endtime", "2026-02-01T00:00:00Z")); !errors.IsValidation(err) {
		t.Fatalf("Parse err = %v, want a validation error", err)
	}
}
