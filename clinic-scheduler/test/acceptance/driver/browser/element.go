package browser

import (
	"fmt"

	"github.com/chromedp/chromedp"
)

// Element is how the browser shows one element of a page.
type Element struct {
	// Text is the element's visible text.
	Text string
	// Color is the computed text colour, for example "rgb(15, 23, 42)".
	Color string
	// Background is the computed background colour, "rgba(0, 0, 0, 0)" when the element
	// has none and shows what is behind it.
	Background string
}

// Elements returns the elements of the current page that match the CSS selector, in
// document order. It returns none when nothing matches.
func (s *Session) Elements(selector string) ([]Element, error) {
	nodes, err := chromedp.Run(s.ctx, chromedp.Nodes(chromedp.CSSAll(selector), chromedp.AtLeast(0)))
	if err != nil {
		return nil, fmt.Errorf("find %s: %w", selector, err)
	}

	elements := make([]Element, 0, len(nodes))

	for _, node := range nodes {
		id := chromedp.NodeIDs{node.NodeID}

		text, textErr := chromedp.Run(s.ctx, chromedp.Text(id))
		if textErr != nil {
			return nil, fmt.Errorf("read the text of %s: %w", selector, textErr)
		}

		styles, styleErr := chromedp.Run(s.ctx, chromedp.ComputedStyle(id))
		if styleErr != nil {
			return nil, fmt.Errorf("read the style of %s: %w", selector, styleErr)
		}

		element := Element{Text: text}

		for _, style := range styles {
			switch style.Name {
			case "color":
				element.Color = style.Value
			case "background-color":
				element.Background = style.Value
			}
		}

		elements = append(elements, element)
	}

	return elements, nil
}
