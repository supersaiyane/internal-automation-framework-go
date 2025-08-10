package policy

import (
	"fmt"
	"os"
	"strings"
	"gopkg.in/yaml.v3"
)

type Rule struct {
	Subject string   `yaml:"subject"`
	Env     string   `yaml:"env"`
	Allow   []string `yaml:"allow"`
	Deny    []string `yaml:"deny"`
}
type Policy struct { Rules []Rule `yaml:"rules"` }

func Load(path string) (*Policy, error) {
	b, err := os.ReadFile(path)
	if err != nil { return nil, err }
	var p Policy
	if err := yaml.Unmarshal(b, &p); err != nil { return nil, err }
	return &p, nil
}
func Check(p *Policy, subject, env, command string) error {
	matched := []Rule{}
	for _, r := range p.Rules {
		if (r.Subject == "*" || strings.EqualFold(r.Subject, subject)) &&
		   (r.Env == "*" || strings.EqualFold(r.Env, env)) {
			matched = append(matched, r)
		}
	}
	for _, r := range matched {
		for _, d := range r.Deny {
			if strings.HasPrefix(command, d) { return fmt.Errorf("policy deny: %s", command) }
		}
	}
	for _, r := range matched {
		for _, a := range r.Allow {
			if strings.HasPrefix(command, a) { return nil }
		}
	}
	if len(matched) > 0 { return fmt.Errorf("policy no-allow: %s", command) }
	return nil
}
