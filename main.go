package main

import (
	"image"
	"image/color"

	"gioui.org/app"
	"gioui.org/f32"
	"gioui.org/gesture"
	"gioui.org/io/event"
	"gioui.org/io/pointer"
	"gioui.org/layout"
	"gioui.org/op"
	"gioui.org/op/clip"
	"gioui.org/op/paint"
	"gioui.org/unit"
	"gioui.org/widget/material"
)

const (
	gridSize   = 20
	dotRadius  = 1
	nodeWidth  = 200
	nodeHeight = 64
	nodeRadius = 8
	// dragSpeed scales node movement vs cursor: 1.0 = 1:1, >1 = faster
	dragSpeed = 1
)

var (
	gridColor     = color.NRGBA{R: 220, G: 220, B: 220, A: 255}
	nodeBgColor   = color.NRGBA{R: 255, G: 255, B: 255, A: 255}
	nodeEdgeColor = color.NRGBA{R: 180, G: 180, B: 180, A: 255}
	edgeColor     = color.NRGBA{R: 120, G: 120, B: 120, A: 255}
)

type Node struct {
	ID    int
	X, Y  float32
	Label string
	drag  gesture.Drag
}

type Edge struct {
	From, To int
}

type Graph struct {
	Nodes []*Node
	Edges []Edge
	Theme *material.Theme

	draggingNode  *Node
	dragStartPos  f32.Point
	dragStartNode f32.Point
}

func (g *Graph) Node(id int) *Node {
	for _, n := range g.Nodes {
		if n.ID == id {
			return n
		}
	}
	return nil
}

func (g *Graph) AddNode(x, y float32, label string) {
	id := 0
	for _, n := range g.Nodes {
		if n.ID >= id {
			id = n.ID + 1
		}
	}
	g.Nodes = append(g.Nodes, &Node{ID: id, X: x, Y: y, Label: label})
}

func (g *Graph) AddEdge(from, to int) {
	g.Edges = append(g.Edges, Edge{From: from, To: to})
}

func main() {
	graph := &Graph{Theme: material.NewTheme()}
	graph.AddNode(100, 100, "Input")
	graph.AddNode(400, 100, "Process")
	graph.AddNode(250, 280, "Output")
	graph.AddEdge(0, 1)
	graph.AddEdge(1, 2)
	graph.AddEdge(0, 2)

	go func() {
		w := new(app.Window)
		w.Option(app.Title("Flow Canvas"))
		w.Option(app.Size(unit.Dp(800), unit.Dp(600)))

		var ops op.Ops
		for {
			switch e := w.Event().(type) {
			case app.DestroyEvent:
				return
			case app.FrameEvent:
				gtx := app.NewContext(&ops, e)
				graph.Layout(gtx)
				e.Frame(gtx.Ops)
			}
		}
	}()
	app.Main()
}

func (g *Graph) Layout(gtx layout.Context) {
	// Draw grid (behind everything)
	drawGrid(gtx.Ops, gtx.Metric, gtx.Constraints.Max)

	// Draw edges (behind nodes)
	for _, e := range g.Edges {
		from := g.Node(e.From)
		to := g.Node(e.To)
		if from != nil && to != nil {
			drawEdge(gtx.Ops, from, to)
		}
	}

	// Draw nodes and handle drag
	for _, n := range g.Nodes {
		g.layoutNode(gtx, n)
	}
}

func drawGrid(ops *op.Ops, metric unit.Metric, size image.Point) {
	px := metric.Dp(unit.Dp(gridSize))
	if px < 1 {
		px = 20
	}
	r := metric.Dp(unit.Dp(dotRadius))
	if r < 1 {
		r = 2
	}
	paint.ColorOp{Color: gridColor}.Add(ops)
	for x := 0; x <= size.X; x += px {
		for y := 0; y <= size.Y; y += px {
			dot := clip.Ellipse(image.Rect(x-r, y-r, x+r, y+r))
			stack := dot.Op(ops).Push(ops)
			paint.PaintOp{}.Add(ops)
			stack.Pop()
		}
	}
}

func drawEdge(ops *op.Ops, from, to *Node) {
	sx := from.X + float32(nodeWidth)
	sy := from.Y + float32(nodeHeight)/2
	tx := to.X
	ty := to.Y + float32(nodeHeight)/2
	// Simple line; could use bezier for curved edge
	var path clip.Path
	path.Begin(ops)
	path.MoveTo(f32.Pt(sx, sy))
	path.LineTo(f32.Pt(tx, ty))
	paint.FillShape(ops, edgeColor, clip.Stroke{
		Path:  path.End(),
		Width: 2,
	}.Op())
}

func (g *Graph) layoutNode(gtx layout.Context, n *Node) {
	ops := gtx.Ops
	offset := image.Pt(int(n.X), int(n.Y))
	defer op.Offset(offset).Push(ops).Pop()

	nodeSize := image.Pt(nodeWidth, nodeHeight)
	// Hit area for drag
	area := clip.Rect{Max: nodeSize}.Push(ops)
	event.Op(ops, n)
	n.drag.Add(ops)
	pointer.CursorGrab.Add(ops)
	area.Pop()

	// Process drag events
	for {
		ev, ok := n.drag.Update(gtx.Metric, gtx.Source, gesture.Both)
		if !ok {
			break
		}
		switch ev.Kind {
		case pointer.Press:
			g.draggingNode = n
			g.dragStartPos = ev.Position
			g.dragStartNode = f32.Pt(n.X, n.Y)
		case pointer.Move, pointer.Drag:
			if g.draggingNode == n {
				dx := (ev.Position.X - g.dragStartPos.X) * dragSpeed
				dy := (ev.Position.Y - g.dragStartPos.Y) * dragSpeed
				n.X = g.dragStartNode.X + dx
				n.Y = g.dragStartNode.Y + dy
				gtx.Source.Execute(op.InvalidateCmd{})
			}
		case pointer.Release:
			if g.draggingNode == n {
				g.draggingNode = nil
			}
		}
	}

	// Draw node background (rounded rect)
	rr := clip.UniformRRect(image.Rect(0, 0, nodeWidth, nodeHeight), nodeRadius)
	defer rr.Push(ops).Pop()
	paint.ColorOp{Color: nodeBgColor}.Add(ops)
	paint.PaintOp{}.Add(ops)

	// Draw node border
	paint.FillShape(ops, nodeEdgeColor, clip.Stroke{
		Path:  rr.Path(ops),
		Width: 1.5,
	}.Op())

	// Draw label
	if g.Theme != nil && n.Label != "" {
		labelGTX := gtx
		labelGTX.Constraints = layout.Exact(nodeSize)
		inset := layout.UniformInset(unit.Dp(8))
		inset.Layout(labelGTX, func(gtx layout.Context) layout.Dimensions {
			l := material.H6(g.Theme, n.Label)
			l.TextSize = unit.Sp(14)
			l.Color = color.NRGBA{R: 40, G: 40, B: 40, A: 255}
			return l.Layout(gtx)
		})
	}
}
