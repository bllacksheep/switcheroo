package main

import "testing"

type TestCase struct {
	Name   string
	Label  string
	Expect string
}

func TestLex(t *testing.T) {

	// simple parse should return "label" when no parsing required
	valid := []TestCase{
		{"noLable", "test", "test"},
		{"workingLable", "${test}", "test"},
	}

	for _, tc := range valid {
		t.Run(tc.Name, func(t *testing.T) {

			if parsed := simpleLexer(tc.Label); parsed != tc.Expect {
				t.Errorf("expected: %v, got: %v\n", tc.Expect, parsed)
			}
		})
	}

	// simplelex should return empty string when label is broken
	invalid := []TestCase{
		{"doubleLeadingBrace", "${{test}", "{test"},
		{"doubleFinalBrace", "${test}}", "test}"},
		{"doubleLeadingDollar", "$${test}", ""},
		{"missingLeadingBrace", "$test}", ""},
		{"missingFinalBrace", "$test}", ""},
	}

	for _, tc := range invalid {
		t.Run(tc.Name, func(t *testing.T) {

			if parsed := simpleLexer(tc.Label); parsed != tc.Expect {
				t.Errorf("expected: %v, got: %v\n", tc.Expect, parsed)
			}
		})
	}
}
