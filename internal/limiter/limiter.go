package limiter

import (
	"fmt"
	"net/http"

	"github.com/redis/go-redis/v9"

	ratelimit "github.com/AbePlays/go-rate-limiter-system-design/ratelimit"
)

// New builds the shared Redis-backed rate-limit policy set from defaults plus
// POLICY_<name>_* environment variables. Invalid policy config is an error.
func New(client *redis.Client) (*ratelimit.PolicySet, error) {
	if client == nil {
		return nil, fmt.Errorf("ratelimit: nil redis client")
	}
	specs, err := loadPolicySpecs()
	if err != nil {
		return nil, err
	}
	return newPolicySet(client, specs)
}

// IPKey keys requests by the client IP resolved by the rate limiter (which
// honors TRUSTED_PROXY_HOPS). The shortener has no accounts or API keys, so the
// client address is the only identity available.
func IPKey(r *http.Request) string {
	return ratelimit.ClientIP(r)
}
