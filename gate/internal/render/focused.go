package render

import (
	"regexp"
	"sort"
	"strings"
)

// The `focused` diff order (PROTOCOL.md R12.1, frozen in R12.2; run 12 R12-H1): the same budget as the diff's own
// order, spent on test files first, then source, then configuration and docs, then lockfiles / generated / vendored /
// binary paths. Inside a class the diff's own order is kept.
//
// This file is a port of mergeone/data/focused.py (classify_path, split_diff, focused_diff) and produces the
// identical text. gate/testdata/focused_fixture.json is the golden output of the Python functions;
// focused_test.go checks the port against it. The classifier was frozen with the run; do not tune it here.

// FocusedBudget is focused.py DIFF_BUDGET: the number of diff characters a state shows.
const FocusedBudget = 4000

// Path classes, in the order they are shown.
const (
	ClassTest = 1 + iota
	ClassSource
	ClassConfig
	ClassLow
)

func set(xs ...string) map[string]bool {
	m := make(map[string]bool, len(xs))
	for _, x := range xs {
		m[x] = true
	}
	return m
}

var (
	lockfiles = set("package-lock.json", "npm-shrinkwrap.json", "yarn.lock", "pnpm-lock.yaml", "bun.lockb", "bun.lock", "cargo.lock", "go.sum",
		"poetry.lock", "uv.lock", "pipfile.lock", "gemfile.lock", "composer.lock", "packages.lock.json", "flake.lock", "mix.lock",
		"podfile.lock", "pubspec.lock", "gradle.lockfile")
	lowDirs     = set("vendor", "vendored", "node_modules", "third_party", "third-party", "dist", "build", "out", "__snapshots__", "__generated__", "generated", ".yarn")
	lowSuffixes = []string{".lock", ".min.js", ".min.css", ".map", ".snap", ".pb.go", "_pb2.py", "_pb2_grpc.py", ".pb.cc", ".pb.h", ".g.dart", ".g.cs",
		".designer.cs", ".svg", ".png", ".jpg", ".jpeg", ".gif", ".ico", ".webp", ".pdf", ".woff", ".woff2", ".ttf", ".eot", ".zip", ".gz", ".bin"}
	lowRE    = regexp.MustCompile(`(^|[._-])generated([._-]|$)|^zz_generated`)
	testDirs = set("test", "tests", "__tests__", "spec", "specs", "e2e", "testing", "testdata", "test-data", "fixtures", "__mocks__",
		"integration-tests", "integration_tests", "unittests", "cypress", "playwright")
	// Python re.match anchors at the start only; every alternative carries its own end anchor.
	testRE = regexp.MustCompile(`^(?:test_[^\n]*\.py$|[^\n]*_test\.(py|go|rb|cc|cpp|c|rs|dart|exs?)$|[^\n]*\.(test|spec|e2e)\.[cm]?[jt]sx?$|[^\n]*(Test|Tests|IT|Spec)\.(java|kt|cs|scala|groovy|swift)$` +
		`|conftest\.py$|[^\n]*_spec\.rb$|[^\n]*Tests?\.(m|mm)$)`)
	configNames = set("dockerfile", "makefile", "justfile", "procfile", "license", "notice", "codeowners", "owners", ".gitignore", ".gitattributes",
		".editorconfig", ".dockerignore", ".npmrc", ".nvmrc")
	configDirs     = set(".github", ".circleci", ".vscode", ".devcontainer", ".husky", "docs", "doc")
	configSuffixes = []string{".json", ".jsonc", ".json5", ".yaml", ".yml", ".toml", ".ini", ".cfg", ".conf", ".env", ".properties", ".xml", ".md", ".mdx", ".rst",
		".txt", ".adoc", ".csproj", ".props", ".targets", ".sln", ".gradle", ".tf", ".tfvars", ".resx", ".plist"}
	fileHdrRE = regexp.MustCompile(`(?m)^diff --git a/(.*?) b/(.*)$`)
)

func hasSuffixOf(s string, suffixes []string) bool {
	for _, x := range suffixes {
		if strings.HasSuffix(s, x) {
			return true
		}
	}
	return false
}

// pyStrip is Python str.strip() for the whitespace a path can carry.
func pyStrip(s string) string { return strings.Trim(s, " \t\n\r\v\f") }

// ClassifyPath is focused.py classify_path: the class of one changed path, read from the path alone. The order of
// the checks is part of the rule: low first (a snapshot under __tests__ is generated output, not a test), then
// test, then config, else source.
func ClassifyPath(path string) int {
	orig := strings.ReplaceAll(pyStrip(path), `\`, "/")
	p := strings.ToLower(orig)
	var parts []string
	for _, x := range strings.Split(p, "/") {
		if x != "" {
			parts = append(parts, x)
		}
	}
	if len(parts) == 0 {
		return ClassSource
	}
	base, dirs := parts[len(parts)-1], parts[:len(parts)-1]
	in := func(m map[string]bool) bool {
		for _, d := range dirs {
			if m[d] {
				return true
			}
		}
		return false
	}
	if lockfiles[base] || in(lowDirs) || hasSuffixOf(base, lowSuffixes) || lowRE.MatchString(base) {
		return ClassLow
	}
	origBase := orig[strings.LastIndex(orig, "/")+1:]
	if in(testDirs) || testRE.MatchString(origBase) || testRE.MatchString(base) {
		return ClassTest
	}
	if configNames[base] || strings.HasPrefix(base, "dockerfile.") || strings.HasPrefix(base, ".env") || in(configDirs) || hasSuffixOf(base, configSuffixes) {
		return ClassConfig
	}
	return ClassSource
}

// DiffSection is one file's part of a unified diff. Path is "" for text before the first `diff --git` header.
type DiffSection struct{ Path, Text string }

// SplitDiff is focused.py split_diff: the diff's sections in its own order; joining them gives the input back.
func SplitDiff(diff string) []DiffSection {
	heads := fileHdrRE.FindAllStringSubmatchIndex(diff, -1)
	if len(heads) == 0 {
		if diff == "" {
			return nil
		}
		return []DiffSection{{"", diff}}
	}
	var out []DiffSection
	if heads[0][0] > 0 {
		out = append(out, DiffSection{"", diff[:heads[0][0]]})
	}
	for i, m := range heads {
		end := len(diff)
		if i+1 < len(heads) {
			end = heads[i+1][0]
		}
		out = append(out, DiffSection{diff[m[4]:m[5]], diff[m[0]:end]})
	}
	return out
}

// FocusedDiff is focused.py focused_diff: the first budget characters of the diff's file sections reordered by
// class, and whether characters were left out. Lengths count characters, as in Python.
func FocusedDiff(diff string, budget int) (string, bool) {
	sections := SplitDiff(diff)
	order := make([]int, len(sections))
	class := make([]int, len(sections))
	for i, s := range sections {
		order[i] = i
		if s.Path == "" {
			class[i] = ClassTest - 1
		} else {
			class[i] = ClassifyPath(s.Path)
		}
	}
	sort.SliceStable(order, func(a, b int) bool { return class[order[a]] < class[order[b]] })
	var sb strings.Builder
	left := budget
	for _, i := range order {
		if left <= 0 {
			break
		}
		take := Chars(sections[i].Text, left)
		sb.WriteString(take)
		left -= CharLen(take)
	}
	out := sb.String()
	return out, len(out) < len(diff)
}
