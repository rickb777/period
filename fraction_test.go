package period

import (
	"testing"

	"github.com/asp24/decimal"
)

// Only the last field can have a fraction, so results must never break that rule,
// otherwise they cannot be parsed again.
func TestArithmeticResultsCanBeParsed(t *testing.T) {
	add := func(a, b string) (Period, error) { return MustParse(a).Add(MustParse(b)) }
	mul := func(a, f string) (Period, error) { return MustParse(a).Mul(decimal.MustParse(f)) }

	cases := map[string]struct {
		result   Period
		err      error
		expected string // empty when an error is expected
	}{}
	check := func(name, expected string, result Period, err error) {
		cases[name] = struct {
			result   Period
			err      error
			expected string
		}{result, err, expected}
	}

	r, err := add("PT1.5M", "PT1S")
	check("minutes into seconds", "PT1M31S", r, err)
	r, err = add("PT1.5H", "PT50M")
	check("hours into minutes", "PT2H20M", r, err)
	r, err = add("P1.5Y", "P1M")
	check("years into months", "P1Y7M", r, err)
	r, err = add("P1.5W", "P1D")
	check("weeks into days", "P1W4.5D", r, err)
	r, err = add("P1.5D", "PT1H")
	check("days cannot move", "", r, err)
	r, err = mul("P1DT1H", "1.5")
	check("days cannot move when multiplying", "", r, err)
	r, err = mul("PT1H1M", "1.5")
	check("hours into minutes when multiplying", "PT1H31.5M", r, err)

	check("days to years", "P1YT19H10M48S", MustParse("P366DT1H").NormaliseDaysToYears(), nil)
	check("days to years with fraction", "P1YT19H40M48S", MustParse("P366DT1.5H").NormaliseDaysToYears(), nil)

	for name, c := range cases {
		if c.expected == "" {
			if c.err == nil {
				t.Errorf("%s: expected an error, got %s", name, c.result)
			}
			continue
		}
		if c.err != nil {
			t.Errorf("%s: %v", name, c.err)
		} else if got := c.result.String(); got != c.expected {
			t.Errorf("%s: got %s, expected %s", name, got, c.expected)
		} else if _, err := Parse(got); err != nil {
			t.Errorf("%s: %v", name, err)
		}
	}
}
