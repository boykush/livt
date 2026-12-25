package uri_test

import (
	"testing"

	"github.com/boykush/livt/internal/uri"
	"github.com/boykush/livt/internal/uri/uritest"
)

// livt:ubiquitous-rule livt-uri-readable-and-has-a-page
func TestEveryShapeReadsItsOwnURIsAndLandsThemOnAPage(t *testing.T) {
	for _, shape := range uri.Shapes {
		raw := uritest.Fill(t, shape.Template)
		p, ok := shape.Parse(raw)
		if !ok {
			t.Errorf("%s does not read %s", shape.Template, raw)
			continue
		}
		if p.Kind != shape.Kind {
			t.Errorf("%s read %s as %q, want %q", shape.Template, raw, p.Kind, shape.Kind)
		}
		if p.String() != raw {
			t.Errorf("%s read %s and wrote it back as %s", shape.Template, raw, p.String())
		}
		if shape.Page(p) == "" {
			t.Errorf("%s lands %s nowhere", shape.Template, raw)
		}
		// A URI arriving as free text has to reach the same shape.
		if any, ok := uri.Parse(raw); !ok || any != p {
			t.Errorf("Parse(%s) = %+v, %v; want what %s reads", raw, any, ok, shape.Template)
		}
	}
}

func TestNoShapeReadsAnothersURI(t *testing.T) {
	for _, shape := range uri.Shapes {
		raw := uritest.Fill(t, shape.Template)
		for _, other := range uri.Shapes {
			if other.Template == shape.Template {
				continue
			}
			if _, ok := other.Parse(raw); ok {
				t.Errorf("%s read %s, which is %s's", other.Template, raw, shape.Template)
			}
		}
	}
}
