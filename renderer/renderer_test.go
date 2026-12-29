package renderer_test

import (
	"fmt"
	"strings"
	"testing"

	gherkin "github.com/cucumber/gherkin/go/v28"
	"github.com/stretchr/testify/assert"

	"github.com/raviqqe/gherkin2markdown/renderer"
)

func TestNew(t *testing.T) {
	renderer.New()
}

func TestRendererRender(t *testing.T) {
	for _, ss := range [][2]string{
		{
			"Feature: Foo",
			"# Foo\n",
		},
		{`
Feature: Foo
  Scenario: Bar
    Given that
    When I do something
    Then something happens`, `
# Foo

## Bar

_Given_ that

_When_ I do something

_Then_ something happens.`,
		},
		{`
Feature: Foo
  @smoke @fast
  @api
  Scenario: Bar
    A description.
    Given a file

  Scenario: Baz
    When I do something`, `
# Foo

## Bar

A description.

Tags: @smoke @fast @api

_Given_ a file.

## Baz

_When_ I do something.`,
		},
		{`
@feature
Feature: Foo
  @rule
  Rule: Bar
    @case:<something>
    Scenario Outline: Baz
      When I do <something>
      @first
      Examples: One
        A description.
        | something |
        | cooking   |
      @second
      Examples:
        | something |
        | coding    |`, `
# Foo

Tags: @feature

## Bar

Tags: @rule

### Baz

Tags: @case:\<something\>

_When_ I do \<something\>.

#### Examples

##### One

A description.

Tags: @first

| something |
|-----------|
| cooking   |

Tags: @second

| something |
|-----------|
| coding    |`,
		},
		{`
Feature: Foo
  Scenario: Bar
    When I do something:
    """sh
    foo
    """`, fmt.Sprintf(`
# Foo

## Bar

_When_ I do something:

%[1]ssh
foo
%[1]s`, "```"),
		},
		{`
Feature: Foo

  bar`, `
# Foo

bar`,
		},
		{`
Feature: Foo
  Scenario: Bar

    baz`, `
# Foo

## Bar

baz`,
		},
		{`
Feature: Foo
  Background: Bar
    When I do something`, `
# Foo

## Background (Bar)

_When_ I do something.`,
		},
		{`
Feature: Foo
  Background: Bar
  Given Baz:
    | foo |
    | bar |`, `
# Foo

## Background (Bar)

_Given_ Baz:

|     |
|-----|
| foo |
| bar |`,
		},
		{`
Feature: Foo
  Background: Bar
  Given Baz:
    | foo | baz |
    | bar | qux |`, `
# Foo

## Background (Bar)

_Given_ Baz:

|     |     |
|-----|-----|
| foo | baz |
| bar | qux |`,
		},
		{`
Feature: Foo
  Scenario Outline: Bar
    When <someone> does <something>.
    Examples:
      | someone | something |
      | I       | cooking   |
      | You     | coding    |`, `
# Foo

## Bar

_When_ \<someone\> does \<something\>.

### Examples

| someone | something |
|---------|-----------|
| I       | cooking   |
| You     | coding    |`},
		{`
Feature: Foo
  Scenario Outline: Bar
    When <someone> does <something>.
    Examples: Baz
      | someone | something |
      | I       | cooking   |
      | You     | coding    |`, `
# Foo

## Bar

_When_ \<someone\> does \<something\>.

### Examples

#### Baz

| someone | something |
|---------|-----------|
| I       | cooking   |
| You     | coding    |`},
		{`
Feature: Foo
  Scenario Outline: Bar
    When <someone> does <something>.
    Examples: Baz
      foo bar baz.

      | someone | something |
      | I       | cooking   |
      | You     | coding    |`, `
# Foo

## Bar

_When_ \<someone\> does \<something\>.

### Examples

#### Baz

foo bar baz.

| someone | something |
|---------|-----------|
| I       | cooking   |
| You     | coding    |`},
		{`
Feature: Foo
  Scenario Outline: Bar
    When <someone> does <something>.
    Examples: Baz
      | someone |
      | I       |
      | You     |
    Examples: Blah
      | something |
      | cooking   |
      | coding    |`, `
# Foo

## Bar

_When_ \<someone\> does \<something\>.

### Examples

#### Baz

| someone |
|---------|
| I       |
| You     |

#### Blah

| something |
|-----------|
| cooking   |
| coding    |`}, {`
Feature: Foo
  Rule: Bar
    Example: Baz
      When qux
`, `
# Foo

## Bar

### Baz

_When_ qux.
`},
	} {
		d, err := gherkin.ParseGherkinDocument(strings.NewReader(ss[0]), func() string { return "" })

		assert.Nil(t, err)
		assert.Equal(t, strings.TrimSpace(ss[1])+"\n", renderer.New().Render(d))
	}
}
