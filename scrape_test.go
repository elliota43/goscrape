package goscrape

import (
	"testing"
)

// A sample HTML snippet to test against
const sampleHTML = `
<html>
<body>
	<div id="main">
		<h1 class="title">Hello World</h1>
		<p class="content">This is a paragraph.</p>
		<input name="email" value="test@example.com" />
		<input type="submit" value="Go" />
		<div class="nested">
			<span>Deep Text</span>
		</div>
	</div>
</body>
</html>
`

func TestSelectors(t *testing.T) {
	// 1. Parse the fake HTML
	doc, err := Parse(sampleHTML)
	if err != nil {
		t.Fatalf("Failed to parse HTML: %v", err)
	}

	// 2. Test Tag Selector
	h1 := doc.Find("h1")
	if h1.Text() != "Hello World" {
		t.Errorf("Expected 'Hello World', got '%s'", h1.Text())
	}

	// 3. Test Class Selector
	p := doc.Find(".content")
	if p.Text() != "This is a paragraph." {
		t.Errorf("Expected paragraph text, got '%s'", p.Text())
	}

	// 4. Test ID Selector
	main := doc.Find("#main")
	if len(main.Elements) != 1 {
		t.Errorf("Expected 1 #main element, got %d", len(main.Elements))
	}

	// 5. Test Attribute Selector
	input := doc.Find("input[name='email']")
	val := input.Attr("value")
	if val != "test@example.com" {
		t.Errorf("Expected email value, got '%s'", val)
	}
}

func TestChaining(t *testing.T) {
	doc, _ := Parse(sampleHTML)

	// Find .nested -> Find span -> Get Text
	text := doc.Find(".nested").Find("span").Text()

	if text != "Deep Text" {
		t.Errorf("Chaining failed. Expected 'Deep Text', got '%s'", text)
	}
}

func TestNotFound(t *testing.T) {
	doc, _ := Parse(sampleHTML)

	// Should not crash if nothing is found
	missing := doc.Find("non-existent-tag").Text()
	if missing != "" {
		t.Errorf("Expected empty string for missing element, got '%s'", missing)
	}
}
