package period

import (
	"testing"

	"github.com/asp24/decimal"
	"github.com/rickb777/expect"
)

// Only the last field can have a fraction, so results must never break that rule,
// otherwise they cannot be parsed again.
func TestArithmeticResultsCanBeParsed(t *testing.T) {
	type testCase struct {
		expected ISOString
		result   Period
		err      error
	}

	cases := map[string]testCase{}

	r, err := MustParse("PT1.5M").Add(MustParse("PT1S"))
	cases["minutes into seconds"] = testCase{expected: "PT1M31S", result: r, err: err}

	r, err = MustParse("PT1.5H").Add(MustParse("PT50M"))
	cases["hours into minutes"] = testCase{expected: "PT2H20M", result: r, err: err}

	r, err = MustParse("P1.5Y").Add(MustParse("P1M"))
	cases["years into months"] = testCase{expected: "P1Y7M", result: r, err: err}

	r, err = MustParse("P1.5W").Add(MustParse("P1D"))
	cases["weeks into days"] = testCase{expected: "P1W4.5D", result: r, err: err}

	r, err = MustParse("PT1H1M").Mul(decimal.MustParse("1.5"))
	cases["hours into minutes when multiplying"] = testCase{expected: "PT1H31.5M", result: r, err: err}

	for name, c := range cases {
		expect.Error(c.err).I(name).ToBeNil(t)

		if c.err == nil {
			got := c.result.Period()
			expect.String(got).I(name).ToBe(t, c.expected)

			_, err2 := Parse(got)
			expect.Error(err2).I(name).ToBeNil(t)
		}
	}
}
