package widgets

import (
	"net/http"

	"github.com/a-h/templ"
	"github.com/goiridium/iridium/core/context/ctxWidget"
	"github.com/goiridium/iridium/core/field/fieldUtil"
	"github.com/goiridium/iridium/core/tools"
	"github.com/goiridium/iridium/core/widget"
	"github.com/goiridium/iridium/network/wrapper"

	"github.com/goiridium/iridium-specs/sandbox/examples"
)

// Examples for v1/docs/widgets/custom.md.

// #region resolvable
// GoalWidget shows progress towards a target as a bar.
type GoalWidget struct {
	// WidgetResolvable holds the slug, label, hidden flag and grid span
	// every widget shares, and checks Hidden for the page.
	widget.WidgetResolvable[*ctxWidget.Widget]
	target  int
	current func(ctx *ctxWidget.Widget) int
}

func NewGoalWidget(slug string, target int, current func(ctx *ctxWidget.Widget) int) *GoalWidget {
	return &GoalWidget{
		WidgetResolvable: *widget.NewWidgetResolvable[*ctxWidget.Widget](slug),
		target:           target,
		current:          current,
	}
}

// Label sets the heading above the bar.
func (g *GoalWidget) Label(label string) *GoalWidget {
	tools.SetFieldValue(&g.LabelStr, label)
	return g
}

// SpanFixed sets how many columns of the page's widget grid it takes.
func (g *GoalWidget) SpanFixed(span int) *GoalWidget {
	tools.SetFieldValue(&g.ColumnSpanMap, fieldUtil.ColumnSpanFixed(span))
	return g
}

// Resolve runs the callbacks for this request.
func (g *GoalWidget) Resolve(ctx *ctxWidget.Widget) widget.IWidgetConcrete {
	return &goal{
		WidgetConcrete: g.WidgetResolvable.Resolve(ctx),
		Current:        g.current(ctx),
		Target:         g.target,
	}
}

func (g *GoalWidget) ResolveViaRequest(r *http.Request, w http.ResponseWriter) widget.IWidgetConcrete {
	return g.Resolve(ctxWidget.NewWidgetContext(r, w))
}

// Component renders the widget outside a page's widget list.
func (g *GoalWidget) Component(w http.ResponseWriter, r *http.Request) templ.Component {
	if g.HiddenFor(w, r) {
		return templ.NopComponent
	}
	return g.ResolveViaRequest(r, w).Component()
}

// RegisterRoutes registers nothing: the widget renders with its page.
func (g *GoalWidget) RegisterRoutes(mux wrapper.IMux) {}

// #endregion resolvable

// #region concrete
// goal is a GoalWidget resolved for one request.
type goal struct {
	*widget.WidgetConcrete
	Current int
	Target  int
}

func (g *goal) Percent() int {
	if g.Target <= 0 {
		return 0
	}
	return min(100, g.Current*100/g.Target)
}

func (g *goal) Component() templ.Component {
	return goalView(g)
}

// #endregion concrete

func init() {
	// #region usage
	reading := NewGoalWidget("in-stock-goal", 10, func(ctx *ctxWidget.Widget) int {
		return inStock()
	}).Label("Stock goal")

	members := NewGoalWidget("members-goal", 50, func(ctx *ctxWidget.Widget) int {
		return 27
	}).Label("New members")
	// #endregion usage
	examples.Add("widgets-custom", demoPage("widgets-custom", "Goals").
		HeaderColumns(map[string]int{"md": 2}).
		HeaderWidgets(reading, members).
		FooterWidgets(stockTable()))
}
