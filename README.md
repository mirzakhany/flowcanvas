# Flow Canvas

A React Flow–style node editor built with [Gio](https://gioui.org) (Go immediate-mode GUI).

## Features

- **Grid background** – Dotted grid in the canvas
- **Draggable nodes** – Blocks you can drag around
- **Connections** – Edges between nodes (Input → Process → Output)

## Run

```bash
go run .
```

## Build

```bash
go build -o flowcanvas .
./flowcanvas
```

## Structure

- **main.go** – App entry, window loop, graph model (nodes + edges), grid drawing, node layout with drag handling, edge drawing
- Nodes are rounded rectangles with labels; edges are lines from node right edge to target left edge

## Dependencies

- [gioui.org](https://gioui.org) v0.9.0
