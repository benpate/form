package widget

import (
	"strings"
	"testing"

	"github.com/benpate/html"
	"github.com/stretchr/testify/require"
)

// TestLoadingIcon confirms that the spinner is one closed SVG with eight lines, and leaves its parent open
func TestLoadingIcon(t *testing.T) {

	b := html.New()
	b.Div()
	loadingIcon(b)
	b.Span().InnerText("after").Close()
	b.CloseAll()

	result := b.String()
	require.True(t, strings.HasPrefix(result, `<div><svg class="spinner"`), result)
	require.True(t, strings.HasSuffix(result, `</svg><span>after</span></div>`), result)
	require.Equal(t, 8, strings.Count(result, "<path "))
}
