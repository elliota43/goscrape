[![Go Reference](https://pkg.go.dev/badge/github.com/elliota43/goscrape.svg)](https://pkg.go.dev/github.com/elliota43/gpscrape)
[![Go Report Card](https://goreportcard.com/badge/github.com/elliota43/goscrape)](https://goreportcard.com/report/github.com/elliota43/goscrape)
[![License: MIT](https://img.shields.io/badge/LICENSE-MIT-yellow.svg)](https://opensource.org/licenses/MIT)

# goscrape

**goscrape** is a lightweight, fluent library for parsing and traversing HTML in Go. It wraps the low-level `golang.org/x/net/html` package to provide a clean, chainable API similar to jQuery or standard DOM manipulation tools.

## Why use goscrape?

The standard Go HTML parser is efficient but verbose, requiring manual recursion and pointer traversal.  **goscrape** abstracts the complexity, allowing you to find elements, extract text, and grab attributes with single-lind commands.

* **Fluent API:** Chain methods like `.Find().Find().Text()`.
* **CSS Selectors:** Support for Tags, Classes (`.class`), IDs (`#id`), and Attributes (`input[name="email"]`).
* **Lightweight:** Minimal dependencies.


## Installation

```bash
go get github.com/elliota43/goscrape
```

### Quick Start

#### 1. Basic Scraping

```go
package main

import (
    "fmt"
    "log"
    "github.com/elliota43/goscrape"
)

func main() {
    // Fetch a page
    page, err := goscrape.Fetch("https://example.com")
    if err != nil {
        log.Fatal(err)
    }

    // Extract Title/h1's Text
    title := page.Find("h1").Text()
    fmt.Println("Page Title:", title)
}
```

#### 2. Chaining & Traversal

You can chain `Find` calls to drill down into specific sections of the DOM.

```go
// Find the footer, then find the span inside it, then get the text
version := page.Find("#footer").Find("span.version").Text()
```

#### 3. Iterating Over Lists

Use `.Each()` to iterate over a collection of elements.

```go
// Find all links and print their URLs
page.Find("a").Each(func(i int, e *goscrape.Elements) {
    text := e.Text()
    link := e.Attr("href")
    fmt.Printf("%d: %s -> %s\n", i, text, link)
})
```

### Supported Selectors

| Selector Type | Example | Description |
|--------------|---------|-------------|
| Tag | `div, a, h1` | Selects all elements with the given tag name. |
| Class | `.container, .btn` | Selects all elements containing the specific class. |
| ID | `#header, #main` | Selects the element with the specific ID. |
| Attribute | `input[type="submit"]` | Selects elements with a specific attribute value. |


### Running Tests

The library includes tests to ensure selectors and parsing work as expected.

```bash
go test -v
```
