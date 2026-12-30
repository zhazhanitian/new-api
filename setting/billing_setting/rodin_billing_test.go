package billing_setting

import (
	"math"
	"testing"

	"github.com/QuantumNous/new-api/pkg/billingexpr"
)

func TestRodinDefaultBillingExpr(t *testing.T) {
	expr, ok := GetBillingExpr("rodin-gen-3d-2.5")
	if !ok {
		t.Fatal("rodin default billing expr missing")
	}
	if GetBillingMode("rodin-gen-3d-2.5") != BillingModeTieredExpr {
		t.Fatalf("billing mode = %s", GetBillingMode("rodin-gen-3d-2.5"))
	}

	cases := []struct {
		name string
		body string
		want float64
		tier string
	}{
		{"default medium", `{"model":"rodin-gen-3d-2.5","metadata":{"prompt":"a cube"}}`, 372603, "Medium / Low / Extreme-Low"},
		{"explicit medium", `{"metadata":{"tier":"Gen-2.5-Medium"}}`, 372603, "Medium / Low / Extreme-Low"},
		{"low", `{"metadata":{"tier":"Gen-2.5-Low"}}`, 372603, "Medium / Low / Extreme-Low"},
		{"high", `{"metadata":{"tier":"Gen-2.5-High"}}`, 745205, "High / Extreme-High"},
		{"quality high", `{"metadata":{"quality_level":"high"}}`, 745205, "High / Extreme-High"},
		{"low 12k", `{"metadata":{"tier":"Gen-2.5-Low","texture_mode":"extreme-high"}}`, 1863014, "Low 12K Texture"},
		{"high 12k", `{"metadata":{"tier":"Gen-2.5-Extreme-High","texture_mode":"extreme-high"}}`, 2235616, "High 12K Texture"},
	}
	for _, tc := range cases {
		t.Run(tc.name, func(t *testing.T) {
			cost, trace, err := billingexpr.RunExprWithRequest(expr, billingexpr.TokenParams{}, billingexpr.RequestInput{Body: []byte(tc.body)})
			if err != nil {
				t.Fatal(err)
			}
			if math.Abs(cost-tc.want) > 1e-6 {
				t.Fatalf("cost = %f, want %f", cost, tc.want)
			}
			if trace.MatchedTier != tc.tier {
				t.Fatalf("tier = %s, want %s", trace.MatchedTier, tc.tier)
			}
		})
	}
}
