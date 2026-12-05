package service_test

import (
	"testing"

	"go.temporal.io/server/common/testing/parallelsuite"
	// The services declare their failpoint keys when their packages are initialized.
	_ "go.temporal.io/server/service/history"
	_ "go.temporal.io/server/service/matching"
	"go.temporal.io/testx/failpoint"
)

// noChaosKeys is the expected list of keys protected from wildcard rules.
var noChaosKeys = []string{}

type failpointKeysSuite struct {
	parallelsuite.Suite[*failpointKeysSuite]
}

func TestFailpointKeysSuite(t *testing.T) {
	parallelsuite.Run(t, &failpointKeysSuite{})
}

func (s *failpointKeysSuite) TestNoChaosKeys() {
	var got []string
	for _, key := range failpoint.Keys() {
		if key.Class == failpoint.KeyClassNoChaos {
			got = append(got, key.Name)
		}
	}
	s.ElementsMatch(noChaosKeys, got)
}

func (s *failpointKeysSuite) TestWildcardRuleSkipsNoChaosKeys() {
	registry := failpoint.NewRegistry()
	s.NoError(registry.SetRules(failpoint.RuleSet{Seed: 1, Rules: []failpoint.Rule{{Key: "*", ActivationProbability: 1, Probability: 1}}}))
	keys := failpoint.Keys()
	s.NotEmpty(keys)
	for _, key := range keys {
		if key.Kind != failpoint.KeyKindSwitch {
			continue
		}
		s.Equal(key.Class == failpoint.KeyClassChaos, key.Switch.Trip(registry), key.Name)
	}
}
