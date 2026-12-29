# gherkin2markdown

[![GitHub Action](https://img.shields.io/github/actions/workflow/status/raviqqe/gherkin2markdown/test.yaml?branch=main&style=flat-square)](https://github.com/raviqqe/gherkin2markdown/actions)
[![Codecov](https://img.shields.io/codecov/c/github/raviqqe/gherkin2markdown.svg?style=flat-square)](https://codecov.io/gh/raviqqe/gherkin2markdown)
[![License](https://img.shields.io/github/license/raviqqe/gherkin2markdown.svg?style=flat-square)](LICENSE)

A command to convert Gherkin files into Markdown.

## Installation

```
go install github.com/raviqqe/gherkin2markdown@latest
```

## Usage

```
gherkin2markdown <src_dir> <dest_dir>
```

Tags appear after the description of the feature, rule, scenario, scenario
outline, or examples block where they are declared.

## Example

_Given_ a file named `features/math.feature` with:

```gherkin
Feature: Python
  @smoke @fast
  Scenario: Hello, world!
    Given a file named "main.py" with:
    """python
    print("Hello, world!")
    """
    When I successfully run `python3 main.py`
    Then the stdout should contain exactly "Hello, world!"

  Scenario Outline: Add numbers
    Given a file named "main.py" with:
    """python
    print(<x> + <y>)
    """
    When I successfully run `python3 main.py`
    Then the stdout should contain exactly "<z>"

    Examples:
      | x | y | z |
      | 1 | 2 | 3 |
      | 4 | 5 | 9 |
```

_When_ I successfully run `gherkin2markdown features docs`

_Then_ the file `docs/math.md` should contain exactly:

````markdown
# Python

## Hello, world!

Tags: @smoke @fast

_Given_ a file named "main.py" with:

```python
print("Hello, world!")
```

_When_ I successfully run `python3 main.py`

_Then_ the stdout should contain exactly "Hello, world!".

## Add numbers

_Given_ a file named "main.py" with:

```python
print(<x> + <y>)
```

_When_ I successfully run `python3 main.py`

_Then_ the stdout should contain exactly "\<z\>".

### Examples

| x | y | z |
|---|---|---|
| 1 | 2 | 3 |
| 4 | 5 | 9 |
````

## License

[MIT](LICENSE)
