package browser

import (
	"fmt"
	"slices"

	"github.com/chromedp/cdproto/cdp"
	"github.com/chromedp/cdproto/page"
	"github.com/chromedp/chromedp"
)

// screenHeight is the height, in CSS pixels, of every screen a session shows pages on.
const screenHeight = 800

// Span is the space an element takes on the page, in CSS pixels from the page's left and
// top edges.
type Span struct {
	Left, Right float64
	Top, Bottom float64
}

// Resize shows the tab on a screen width CSS pixels wide, for the current page and every
// page opened later.
func (s *Session) Resize(width int64) error {
	if err := chromedp.Do(s.ctx, chromedp.EmulateViewport(width, screenHeight)); err != nil {
		return fmt.Errorf("resize the screen to %dpx: %w", width, err)
	}

	return nil
}

// ContentWidth returns the width of the current page in CSS pixels, including the part a
// patient only reaches by scrolling sideways.
func (s *Session) ContentWidth() (float64, error) {
	metrics, err := chromedp.Call(s.ctx, page.GetLayoutMetrics, cdp.Empty{})
	if err != nil {
		return 0, fmt.Errorf("measure the page: %w", err)
	}

	return metrics.CSSContentSize.Width, nil
}

// Spans returns the space of each element of the current page that matches the
// CSS selector, in document order. It returns none when nothing matches, and fails when a
// matching element is not displayed.
func (s *Session) Spans(selector string) ([]Span, error) {
	nodes, err := chromedp.Run(s.ctx, chromedp.Nodes(chromedp.CSSAll(selector), chromedp.AtLeast(0)))
	if err != nil {
		return nil, fmt.Errorf("find %s: %w", selector, err)
	}

	spans := make([]Span, 0, len(nodes))

	for _, node := range nodes {
		box, boxErr := chromedp.Run(s.ctx, chromedp.Dimensions(chromedp.NodeIDs{node.NodeID}))
		if boxErr != nil {
			return nil, fmt.Errorf("measure %s: %w", selector, boxErr)
		}

		// A quad lists the x and y of the four corners in turn.
		xs := []float64{box.Border[0], box.Border[2], box.Border[4], box.Border[6]}
		ys := []float64{box.Border[1], box.Border[3], box.Border[5], box.Border[7]}
		spans = append(spans, Span{
			Left:   slices.Min(xs),
			Right:  slices.Max(xs),
			Top:    slices.Min(ys),
			Bottom: slices.Max(ys),
		})
	}

	return spans, nil
}
