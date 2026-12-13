package actions

import (
	"context"
	"fmt"
	"strings"

	"go.laravel.com/db"
	"go.yaml.in/yaml/v3"
)

// ImportResult says what an import added and what it left alone.
type ImportResult struct {
	Added   []string `json:"added"`
	Skipped []string `json:"skipped"`
}

// ImportHomepage adds the services in a Homepage services.yaml: a list of groups, each a list of
// services keyed by name with href, icon, and description. A service already on Home under the
// same group and name is skipped, so importing twice adds nothing.
func ImportHomepage(ctx context.Context, source string) (ImportResult, error) {
	result := ImportResult{Added: []string{}, Skipped: []string{}}

	var groups []map[string][]map[string]homepageService
	if err := yaml.Unmarshal([]byte(source), &groups); err != nil {
		return result, &Problem{"yaml", "That isn't a Homepage services.yaml: " + firstLine(err.Error())}
	}

	existing, err := Services(ctx)
	if err != nil {
		return result, err
	}
	have := map[string]bool{}
	for _, s := range existing {
		have[key(s.GroupName, s.Name)] = true
	}

	var details []ServiceDetails
	for _, group := range groups {
		for groupName, services := range group {
			for _, entry := range services {
				for name, s := range entry {
					if have[key(groupName, name)] {
						result.Skipped = append(result.Skipped, name)
						continue
					}
					have[key(groupName, name)] = true
					details = append(details, ServiceDetails{
						Name: name, Group: groupName, URL: blankNil(&s.Href), Icon: blankNil(&s.Icon),
						Description: blankNil(&s.Description), CheckEnabled: true,
					})
				}
			}
		}
	}
	if len(details) == 0 {
		return result, nil
	}

	err = db.Transaction(ctx, func(ctx context.Context) error {
		for _, d := range details {
			if _, err := CreateService(ctx, d); err != nil {
				if problem, ok := AsProblem(err); ok {
					return &Problem{"yaml", fmt.Sprintf("%s: %s", d.Name, problem.Message)}
				}
				return err
			}
			result.Added = append(result.Added, d.Name)
		}
		return nil
	})

	return result, err
}

type homepageService struct {
	Href        string `yaml:"href"`
	Icon        string `yaml:"icon"`
	Description string `yaml:"description"`
}

func key(group, name string) string {
	return strings.ToLower(group) + "\x00" + strings.ToLower(name)
}

func firstLine(s string) string {
	line, _, _ := strings.Cut(s, "\n")

	return line
}
