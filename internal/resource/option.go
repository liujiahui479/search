package resource

import (
	"time"
)

type PoolOption struct {
	Version        string
	CommonResource []Option
	KVResource     []KVOption
}

type Option struct {
	Name   string
	Driver string
	Type   string `yaml:"Type,omitempty"`

	Reserved map[string]string `yaml:"Reserved,omitempty"`
	Config   map[string]string
}

type KVOption struct {
	Name      string
	Driver    string
	Cache     `yaml:"Cache,omitempty"`
	BizConfig map[string]string `yaml:"BizConfig,omitempty"`
	Source    []Option          `yaml:"Source,omitempty"`
}

type Cache struct {
	Policy    string
	Capacity  int
	TTL       time.Duration
	SmoothExp bool
}

func SortByDepend(kvs []KVOption) []KVOption {

	dependencyGraph := make(map[string][]string)
	inDegree := make(map[string]int)

	for _, kv := range kvs {
		dependencyGraph[kv.Name] = []string{}
		inDegree[kv.Name] = 0
	}

	for _, kv := range kvs {
		for _, dep := range kv.BizConfig {
			if _, exists := dependencyGraph[dep]; exists {
				dependencyGraph[dep] = append(dependencyGraph[dep], kv.Name)
				inDegree[kv.Name]++
			}
		}
	}

	var sorted []KVOption
	queue := []string{}

	for name, degree := range inDegree {
		if degree == 0 {
			queue = append(queue, name)
		}
	}

	for len(queue) > 0 {

		current := queue[0]
		queue = queue[1:]

		for _, kv := range kvs {
			if kv.Name == current {
				sorted = append(sorted, kv)
				break
			}
		}

		for _, neighbor := range dependencyGraph[current] {
			inDegree[neighbor]--
			if inDegree[neighbor] == 0 {
				queue = append(queue, neighbor)
			}
		}
	}

	if len(sorted) != len(kvs) {
		panic("circular dependency detected")
	}

	return sorted
}
