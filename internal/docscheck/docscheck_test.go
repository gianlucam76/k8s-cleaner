/*
Copyright 2026. projectsveltos.io. All rights reserved.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package docscheck_test

import (
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"regexp"
	"strings"

	. "github.com/onsi/ginkgo/v2"
	. "github.com/onsi/gomega"

	"github.com/robfig/cron/v3"
	"sigs.k8s.io/yaml"

	appsv1alpha1 "gianlucam76/k8s-cleaner/api/v1alpha1"
)

const (
	repoRoot = "../.."

	// Number of columns a tab stands for. Markdown treats a tab as up to this
	// many spaces when it computes the indentation of a code block.
	tabWidth = 4

	// Lower bounds on how many Cleaners must be found. They guard against a
	// change in the layout of the repository silently making the checks scan nothing.
	minDocumentationCleaners = 20
	minExampleCleaners       = 40

	// Name of the page used in the tests that build a source by hand.
	testPage = "page.md"
)

var (
	yamlFenceStart = regexp.MustCompile("^\\s*```ya?ml\\s*$")
	fenceEnd       = regexp.MustCompile("^\\s*```\\s*$")
	documentSplit  = regexp.MustCompile(`(?m)^---\s*$`)
	cleanerKind    = regexp.MustCompile(`(?m)^\s*kind:\s*Cleaner\s*$`)
)

// cleanerSource is YAML that is expected to contain a Cleaner, and where it was found.
type cleanerSource struct {
	file    string
	line    int
	content string
}

func (s cleanerSource) location() string {
	return fmt.Sprintf("%s:%d", s.file, s.line)
}

// expandTabs replaces each tab with spaces up to the next multiple of tabWidth.
func expandTabs(line string) string {
	var expanded strings.Builder
	column := 0
	for _, char := range line {
		if char != '\t' {
			expanded.WriteRune(char)
			column++
			continue
		}
		padding := tabWidth - column%tabWidth
		expanded.WriteString(strings.Repeat(" ", padding))
		column += padding
	}
	return expanded.String()
}

func leadingSpaces(line string) int {
	return len(line) - len(strings.TrimLeft(line, " "))
}

// dedent removes the indentation shared by all non-empty lines.
func dedent(lines []string) []string {
	common := -1
	for _, line := range lines {
		if strings.TrimSpace(line) == "" {
			continue
		}
		if indent := leadingSpaces(line); common == -1 || indent < common {
			common = indent
		}
	}

	dedented := make([]string, 0, len(lines))
	for _, line := range lines {
		if len(line) >= common && common > 0 {
			line = line[common:]
		}
		dedented = append(dedented, line)
	}
	return dedented
}

// extractYAMLBlocks returns the fenced yaml code blocks of a markdown page.
// Blocks nested in admonitions are indented: the indentation is removed.
func extractYAMLBlocks(file, markdown string) []cleanerSource {
	var blocks []cleanerSource

	lines := strings.Split(markdown, "\n")
	for i := 0; i < len(lines); i++ {
		if !yamlFenceStart.MatchString(expandTabs(lines[i])) {
			continue
		}

		start := i + 2 // first line of the block, 1-based
		var block []string
		for i++; i < len(lines) && !fenceEnd.MatchString(expandTabs(lines[i])); i++ {
			block = append(block, expandTabs(lines[i]))
		}

		blocks = append(blocks, cleanerSource{
			file: file, line: start, content: strings.Join(dedent(block), "\n"),
		})
	}

	return blocks
}

func walkFiles(root string, include func(path string) bool) []string {
	var files []string
	err := filepath.WalkDir(root, func(path string, entry fs.DirEntry, err error) error {
		if err != nil {
			return err
		}
		if !entry.IsDir() && include(path) {
			files = append(files, path)
		}
		return nil
	})
	Expect(err).To(BeNil())
	return files
}

func documentationSources() []cleanerSource {
	pages := walkFiles(filepath.Join(repoRoot, "docs"), func(path string) bool {
		return filepath.Ext(path) == ".md"
	})
	pages = append(pages, filepath.Join(repoRoot, "README.md"))

	var sources []cleanerSource
	for _, page := range pages {
		content, err := os.ReadFile(page)
		Expect(err).To(BeNil())
		sources = append(sources, extractYAMLBlocks(page, string(content))...)
	}
	return sources
}

func exampleSources() []cleanerSource {
	exampleDirs, err := filepath.Glob(filepath.Join(repoRoot, "examples-*"))
	Expect(err).To(BeNil())

	var sources []cleanerSource
	for _, dir := range exampleDirs {
		files := walkFiles(dir, func(path string) bool {
			return filepath.Ext(path) == ".yaml" || filepath.Ext(path) == ".yml"
		})
		for _, file := range files {
			content, err := os.ReadFile(file)
			Expect(err).To(BeNil())
			sources = append(sources, cleanerSource{file: file, line: 1, content: string(content)})
		}
	}
	return sources
}

// parsedCleaner is a Cleaner found in a source, with where it was found.
type parsedCleaner struct {
	location string
	cleaner  appsv1alpha1.Cleaner
}

// parseCleaners decodes strictly every Cleaner in the source: an unknown field,
// such as a field with the wrong indentation, is an error. YAML documents that
// are not a Cleaner are ignored. The problems found are returned.
func parseCleaners(source cleanerSource) (cleaners []parsedCleaner, problems []string) {
	for _, document := range documentSplit.Split(source.content, -1) {
		if !cleanerKind.MatchString(document) {
			continue
		}

		var cleaner appsv1alpha1.Cleaner
		if err := yaml.UnmarshalStrict([]byte(document), &cleaner); err != nil {
			problems = append(problems, fmt.Sprintf("%s: not a valid Cleaner: %v", source.location(), err))
			continue
		}
		// The document says it is a Cleaner. If it does not read as one, for example
		// because of a wrong indentation, a user copying it gets an error.
		if cleaner.Kind != "Cleaner" {
			problems = append(problems, fmt.Sprintf(
				"%s: contains \"kind: Cleaner\" but cannot be read as a Cleaner (check the indentation)",
				source.location()))
			continue
		}
		cleaners = append(cleaners, parsedCleaner{location: source.location(), cleaner: cleaner})
	}
	return cleaners, problems
}

// wildcardMinuteWithRestriction returns true for a schedule such as "* 0 * * *".
// The minute is a wildcard, so it runs every minute while the other fields match:
// 60 times for "* 0 * * *", not once at midnight. Using a wildcard in every
// field ("* * * * *") is how to ask for a run every minute, and is accepted.
func wildcardMinuteWithRestriction(schedule string) bool {
	fields := strings.Fields(schedule)
	const standardFields = 5
	if len(fields) != standardFields || fields[0] != "*" {
		return false
	}

	for _, field := range fields[1:] {
		if field != "*" && field != "?" {
			return true
		}
	}
	return false
}

// validate returns what is wrong with a Cleaner, if anything.
func validate(parsed *parsedCleaner) []string {
	var problems []string

	name := parsed.cleaner.Name
	if parsed.cleaner.Spec.Action == "" {
		problems = append(problems, fmt.Sprintf(
			"%s: Cleaner %q does not set action, so it defaults to Delete", parsed.location, name))
	}

	schedule := parsed.cleaner.Spec.Schedule
	if schedule != "" {
		if _, err := cron.ParseStandard(schedule); err != nil {
			problems = append(problems, fmt.Sprintf(
				"%s: Cleaner %q has an invalid schedule %q: %v", parsed.location, name, schedule, err))
		} else if wildcardMinuteWithRestriction(schedule) {
			problems = append(problems, fmt.Sprintf(
				"%s: Cleaner %q has schedule %q: the minute is a wildcard, so it runs every minute "+
					"while the other fields match. Set the minute, for example %q",
				parsed.location, name, schedule, "0"+strings.TrimPrefix(schedule, "*")))
		}
	}

	return problems
}

// check returns the problems found in all sources, and how many Cleaners were checked.
func check(sources []cleanerSource) (problems []string, checked int) {
	for _, source := range sources {
		cleaners, parseProblems := parseCleaners(source)
		problems = append(problems, parseProblems...)

		for i := range cleaners {
			checked++
			problems = append(problems, validate(&cleaners[i])...)
		}
	}
	return problems, checked
}

var _ = Describe("Cleaner definitions", func() {
	It("shown in the documentation and in the README are valid", func() {
		problems, checked := check(documentationSources())

		Expect(checked).To(BeNumerically(">=", minDocumentationCleaners))
		Expect(problems).To(BeEmpty(), strings.Join(problems, "\n"))
	})

	It("in the example directories are valid", func() {
		problems, checked := check(exampleSources())

		Expect(checked).To(BeNumerically(">=", minExampleCleaners))
		Expect(problems).To(BeEmpty(), strings.Join(problems, "\n"))
	})

	It("rejects a wildcard minute combined with a restricted hour", func() {
		Expect(wildcardMinuteWithRestriction("* 0 * * *")).To(BeTrue())
		Expect(wildcardMinuteWithRestriction("* 8 * * 1")).To(BeTrue())

		Expect(wildcardMinuteWithRestriction("0 0 * * *")).To(BeFalse())
		Expect(wildcardMinuteWithRestriction("*/5 * * * *")).To(BeFalse())
		Expect(wildcardMinuteWithRestriction("* * * * *")).To(BeFalse())
		Expect(wildcardMinuteWithRestriction("* * * * ?")).To(BeFalse())
		Expect(wildcardMinuteWithRestriction("@every 1h30m")).To(BeFalse())
	})

	It("reports a Cleaner with an indentation error, with no action and with a bad schedule", func() {
		misindented := cleanerSource{file: testPage, line: 10, content: `
apiVersion: apps.projectsveltos.io/v1alpha1
kind: Cleaner
metadata:
  name: misindented
spec:
  action: Scan
  resourcePolicySet:
    resourceSelectors:
    - kind: Job
        group: batch
        version: v1
`}
		problems, _ := check([]cleanerSource{misindented})
		Expect(problems).To(HaveLen(1))
		Expect(problems[0]).To(ContainSubstring(testPage + ":10"))

		noAction := cleanerSource{file: testPage, line: 20, content: `
apiVersion: apps.projectsveltos.io/v1alpha1
kind: Cleaner
metadata:
  name: no-action
spec:
  schedule: "0 * * * *"
`}
		problems, checked := check([]cleanerSource{noAction})
		Expect(checked).To(Equal(1))
		Expect(problems).To(ConsistOf(ContainSubstring("defaults to Delete")))

		everyMinute := cleanerSource{file: testPage, line: 30, content: `
apiVersion: apps.projectsveltos.io/v1alpha1
kind: Cleaner
metadata:
  name: every-minute
spec:
  action: Scan
  schedule: "* 0 * * *"
`}
		problems, _ = check([]cleanerSource{everyMinute})
		Expect(problems).To(ConsistOf(ContainSubstring("runs every minute")))
	})

	It("reports a Cleaner whose first line is indented more than the rest", func() {
		source := cleanerSource{file: testPage, line: 40, content: "\n    apiVersion: apps.projectsveltos.io/v1alpha1\nkind: Cleaner\nmetadata:\n  name: shifted\n"}

		problems, checked := check([]cleanerSource{source})
		Expect(checked).To(BeZero())
		Expect(problems).To(HaveLen(1))
		Expect(problems[0]).To(ContainSubstring(testPage + ":40"))
	})

	It("extracts a code block nested in an admonition and removes its indentation", func() {
		markdown := "text\n\n!!! example \"\"\n\n\t```yaml\n\tkind: Cleaner\n\tspec:\n\t  action: Scan\n\t```\n"

		blocks := extractYAMLBlocks(testPage, markdown)
		Expect(blocks).To(HaveLen(1))
		Expect(blocks[0].line).To(Equal(6))
		Expect(blocks[0].content).To(Equal("kind: Cleaner\nspec:\n  action: Scan"))
	})
})
