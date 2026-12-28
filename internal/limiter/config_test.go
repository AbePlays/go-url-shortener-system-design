package limiter

import (
	"testing"
	"time"

	"github.com/redis/go-redis/v9"
)

func deadRedis(t *testing.T) *redis.Client {
	t.Helper()
	client := redis.NewClient(&redis.Options{
		Addr:        "127.0.0.1:1",
		MaxRetries:  -1,
		DialTimeout: 50 * time.Millisecond,
	})
	t.Cleanup(func() { _ = client.Close() })
	return client
}

func TestDefaultPolicySpecs(t *testing.T) {
	specs, err := parsePolicySpecs(nil)
	if err != nil {
		t.Fatal(err)
	}
	if len(specs) != 2 {
		t.Fatalf("got %d specs, want 2: %+v", len(specs), specs)
	}

	r := specs[0]
	if r.Name != "redirects" || r.Algo != "token_bucket" || r.Capacity != 20 || r.Refill != 5 || r.FailClosed {
		t.Fatalf("redirects default = %+v", r)
	}
	a := specs[1]
	if a.Name != "api" || a.Algo != "sliding_window" || a.Limit != 100 || a.Window != time.Minute || !a.FailClosed {
		t.Fatalf("api default = %+v", a)
	}
}

func TestPolicyOverridesAndCustomPolicy(t *testing.T) {
	environ := []string{
		"POLICY_REDIRECTS_CAPACITY=10",
		"POLICY_REDIRECTS_REFILL_PER_SEC=1.5",
		"POLICY_REDIRECTS_FAIL_CLOSED=true",
		"POLICY_API_ALGO=fixed_window",
		"POLICY_API_LIMIT=10",
		"POLICY_API_WINDOW=30",
		"POLICY_API_FAIL_CLOSED=false",
		"POLICY_LOGIN_ALGO=sliding_window",
		"POLICY_LOGIN_LIMIT=5",
		"POLICY_LOGIN_WINDOW=1m",
	}
	specs, err := parsePolicySpecs(environ)
	if err != nil {
		t.Fatal(err)
	}
	if len(specs) != 3 {
		t.Fatalf("got %d specs, want 3: %+v", len(specs), specs)
	}

	r := specs[0]
	if r.Capacity != 10 || r.Refill != 1.5 || !r.FailClosed {
		t.Fatalf("redirects = %+v", r)
	}
	a := specs[1]
	if a.Algo != "fixed_window" || a.Limit != 10 || a.Window != 30*time.Second || a.FailClosed {
		t.Fatalf("api = %+v", a)
	}
	l := specs[2]
	if l.Name != "login" || l.Algo != "sliding_window" || l.Limit != 5 || l.Window != time.Minute || !l.FailClosed {
		t.Fatalf("login = %+v", l)
	}
}

func TestPolicyOverridesPerPolicyFailureModeOnDeadRedis(t *testing.T) {
	specs, err := parsePolicySpecs([]string{
		"POLICY_REDIRECTS_FAIL_CLOSED=true",
		"POLICY_API_FAIL_CLOSED=false",
	})
	if err != nil {
		t.Fatal(err)
	}
	set, err := newPolicySet(deadRedis(t), specs)
	if err != nil {
		t.Fatal(err)
	}

	if d, _, _ := set.Allow("redirects", "1.2.3.4", "1.2.3.4"); d.Allowed || d.Fallback {
		t.Fatalf("redirects opted fail-closed on dead Redis = %+v", d)
	}
	if d, _, _ := set.Allow("api", "1.2.3.4", "1.2.3.4"); !d.Allowed || !d.Fallback {
		t.Fatalf("api opted fail-open on dead Redis = %+v", d)
	}
}

func TestInvalidPolicyConfig(t *testing.T) {
	cases := map[string][]string{
		"zero limit":      {"POLICY_API_LIMIT=0"},
		"sub-second":      {"POLICY_API_WINDOW=500ms"},
		"fractional sec":  {"POLICY_API_WINDOW=1500ms"},
		"bad algo":        {"POLICY_API_ALGO=leaky_bucket"},
		"unknown setting": {"POLICY_API_BURST=5"},
		"bad bool":        {"POLICY_API_FAIL_CLOSED=maybe"},
		"custom missing":  {"POLICY_LOGIN_LIMIT=5"},
		"bad capacity":    {"POLICY_REDIRECTS_CAPACITY=0"},
		"bad refill":      {"POLICY_REDIRECTS_REFILL_PER_SEC=0"},
	}
	for name, environ := range cases {
		t.Run(name, func(t *testing.T) {
			if _, err := parsePolicySpecs(environ); err == nil {
				t.Fatalf("expected error for %v", environ)
			}
		})
	}
}
