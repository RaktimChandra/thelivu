package server

import (
	"os"
	"path/filepath"
	"regexp"
	"sort"
	"strings"
	"testing"
)

// Every route the server registers is described in contracts/openapi.yaml, and
// every operation the contract describes exists. Path parameters are compared by
// position only ({id} and {clinic} are the same shape).
func TestRoutesMatchContract(t *testing.T) {
	norm := func(p string) string { return regexp.MustCompile(`\{[^}]+\}`).ReplaceAllString(p, "{}") }
	served := map[string]bool{}
	files, _ := filepath.Glob("*.go")
	route := regexp.MustCompile(`mux\.HandleFunc\("([A-Z]+) (/[^"]*)"`)
	for _, f := range files {
		if strings.HasSuffix(f, "_test.go") {
			continue
		}
		b, _ := os.ReadFile(f)
		for _, m := range route.FindAllStringSubmatch(string(b), -1) {
			served[m[1]+" "+norm(m[2])] = true
		}
	}
	spec, err := os.ReadFile("../../../../contracts/openapi.yaml")
	if err != nil {
		t.Fatal(err)
	}
	described := map[string]bool{}
	var path string
	inPaths := false
	for _, line := range strings.Split(string(spec), "\n") {
		if line == "paths:" {
			inPaths = true
			continue
		}
		if inPaths && len(line) > 0 && line[0] != ' ' {
			break
		}
		if m := regexp.MustCompile(`^  (/\S*):\s*$`).FindStringSubmatch(line); m != nil {
			path = norm(m[1])
			continue
		}
		if m := regexp.MustCompile(`^    (get|post|put|patch|delete):`).FindStringSubmatch(line); m != nil && path != "" {
			described[strings.ToUpper(m[1])+" "+path] = true
		}
	}
	// Probes for the load balancer and monitoring, not part of the API.
	internal := map[string]bool{"GET /healthz": true, "GET /readyz": true, "GET /metrics": true}
	var missing, extra []string
	for r := range served {
		if !described[r] && !internal[r] {
			missing = append(missing, r)
		}
	}
	for r := range described {
		if !served[r] {
			extra = append(extra, r)
		}
	}
	sort.Strings(missing)
	sort.Strings(extra)
	if len(missing) > 0 {
		t.Errorf("served but not in the contract:\n  %s", strings.Join(missing, "\n  "))
	}
	if len(extra) > 0 {
		t.Errorf("in the contract but not served:\n  %s", strings.Join(extra, "\n  "))
	}
	if len(served) < 80 {
		t.Fatalf("found only %d routes: the route pattern no longer matches the code", len(served))
	}
}
