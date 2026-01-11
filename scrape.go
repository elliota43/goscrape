package goscrape

import (
	"golang.org/x/net/html"
	"net/http"
	"strings"
)

// Element wraps the raw *html.Node so we can attach our own methods to it.
type Element struct {
	Node *html.Node
}

// Collection wraps a slice of Elements for chaining.
type Collection struct {
	Elements []*Element
}

// Fetch requests a URL and returns a Collection of the root document.
func Fetch(url string) (*Collection, error) {
	resp, err := http.Get(url)
	if err != nil {
		return &Collection{}, err
	}
	defer resp.Body.Close()

	doc, err := html.Parse(resp.Body)
	if err != nil {
		return &Collection{}, err
	}

	return &Collection{Elements: []*Element{{Node: doc}}}, nil
}

// Parse parses a raw HTML strings (for testing)
func Parse(raw string) (*Collection, error) {
	doc, err := html.Parse(strings.NewReader(raw))
	if err != nil {
		return &Collection{}, err
	}
	return &Collection{Elements: []*Element{{Node: doc}}}, nil
}

// Find searches for elements matching the selector string.
func (c *Collection) Find(selector string) *Collection {
	var results []*Element

	match := parseSelector(selector)

	var traverse func(*html.Node)
	traverse = func(n *html.Node) {
		if match(n) {
			results = append(results, &Element{Node: n})
		}
		for child := n.FirstChild; child != nil; child = child.NextSibling {
			traverse(child)
		}
	}

	for _, el := range c.Elements {
		traverse(el.Node)
	}

	return &Collection{Elements: results}
}

type Matcher func(*html.Node) bool

// Text returns the text of the FIRST element
func (c *Collection) Text() string {
	if len(c.Elements) == 0 {
		return ""
	}
	return textOf(c.Elements[0].Node)
}

// AllText returns a slice of text strings for ALL elements in the collection
func (c *Collection) AllText() []string {
	var texts []string
	for _, el := range c.Elements {
		texts = append(texts, textOf(el.Node))
	}
	return texts
}

// Attr returns the attribute of the FIRST element
func (c *Collection) Attr(key string) string {
	if len(c.Elements) == 0 {
		return ""
	}
	for _, a := range c.Elements[0].Node.Attr {
		if a.Key == key {
			return a.Val
		}
	}

	return ""
}

// Each runs a function for every element in the collection
func (c *Collection) Each(f func(int, *Element)) *Collection {
	for i, el := range c.Elements {
		f(i, el)
	}
	return c
}

func textOf(n *html.Node) string {
	if n.Type == html.TextNode {
		return n.Data
	}
	for c := n.FirstChild; c != nil; c = c.NextSibling {
		if c.Type == html.TextNode {
			return c.Data
		}
	}

	return ""
}

func ByTag(tagName string) Matcher {
	return func(n *html.Node) bool { return n.Type == html.ElementNode && n.Data == tagName }
}

func ByClass(className string) Matcher {
	return func(n *html.Node) bool {
		if n.Type != html.ElementNode {
			return false
		}
		for _, a := range n.Attr {
			if a.Key == "class" && strings.Contains(a.Val, className) {
				return true
			}
		}
		return false
	}
}

// parseSelector decides which matcher to use
// Supports: "tag", ".class", "#id", "tag[attr='Val']"
func parseSelector(sel string) Matcher {
	// attribute selector: input[name="email"]
	if strings.Contains(sel, "[") && strings.Contains(sel, "]") {
		parts := strings.Split(sel, "[")
		tagName := parts[0]
		attrPart := strings.TrimSuffix(parts[1], "]")

		attrSplit := strings.Split(attrPart, "=")
		attrKey := attrSplit[0]

		attrVal := strings.Trim(attrSplit[1], `"'`)

		return func(n *html.Node) bool {
			// Check tag
			if tagName != "" && (n.Type != html.ElementNode || n.Data != tagName) {
				return false
			}

			// check attribute
			if n.Type != html.ElementNode {
				return false
			}

			for _, a := range n.Attr {
				if a.Key == attrKey && a.Val == attrVal {
					return true
				}
			}
			return false
		}
	}

	// Class Selector
	if strings.HasPrefix(sel, ".") {
		class := strings.TrimPrefix(sel, ".")
		return func(n *html.Node) bool {
			if n.Type != html.ElementNode {
				return false
			}
			for _, a := range n.Attr {
				if a.Key == "class" && strings.Contains(a.Val, class) {
					return true
				}
			}
			return false
		}
	}

	// ID Selector
	if strings.HasPrefix(sel, "#") {
		id := strings.TrimPrefix(sel, "#")
		return func(n *html.Node) bool {
			if n.Type != html.ElementNode {
				return false
			}
			for _, a := range n.Attr {
				if a.Key == "id" && a.Val == id {
					return true
				}
			}
			return false
		}
	}

	// Tag Selector
	return func(n *html.Node) bool {
		return n.Type == html.ElementNode && n.Data == sel
	}
}
