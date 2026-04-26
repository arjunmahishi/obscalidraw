package layout

type Direction string

const (
	LeftToRight Direction = "right"
	TopToBottom Direction = "down"
)

type Point struct {
	X float64
	Y float64
}

type Node struct {
	ID     string
	Width  float64
	Height float64
}

type Edge struct {
	From string
	To   string
}

type Rect struct {
	X      float64
	Y      float64
	Width  float64
	Height float64
}

const (
	horizontalGap = 160
	verticalGap   = 120
)

func Positions(nodes []Node, edges []Edge, direction Direction) map[string]Rect {
	layers := layers(nodes, edges)
	positions := make(map[string]Rect, len(nodes))
	switch direction {
	case TopToBottom:
		placeTopToBottom(nodes, layers, positions)
	default:
		placeLeftToRight(nodes, layers, positions)
	}
	return positions
}

func placeLeftToRight(nodes []Node, layers map[string]int, positions map[string]Rect) {
	layerWidths, layerY := layerExtents(nodes, layers, true)
	xByLayer := cumulativeOffsets(layerWidths, horizontalGap)
	for _, node := range nodes {
		layer := layers[node.ID]
		positions[node.ID] = Rect{
			X:      xByLayer[layer],
			Y:      layerY[layer],
			Width:  node.Width,
			Height: node.Height,
		}
		layerY[layer] += node.Height + verticalGap
	}
}

func placeTopToBottom(nodes []Node, layers map[string]int, positions map[string]Rect) {
	layerHeights, layerX := layerExtents(nodes, layers, false)
	yByLayer := cumulativeOffsets(layerHeights, verticalGap)
	for _, node := range nodes {
		layer := layers[node.ID]
		positions[node.ID] = Rect{
			X:      layerX[layer],
			Y:      yByLayer[layer],
			Width:  node.Width,
			Height: node.Height,
		}
		layerX[layer] += node.Width + horizontalGap
	}
}

func layerExtents(nodes []Node, layers map[string]int, leftToRight bool) ([]float64, []float64) {
	maxLayer := 0
	for _, layer := range layers {
		if layer > maxLayer {
			maxLayer = layer
		}
	}
	extents := make([]float64, maxLayer+1)
	stackOffsets := make([]float64, maxLayer+1)
	for _, node := range nodes {
		layer := layers[node.ID]
		if leftToRight {
			if node.Width > extents[layer] {
				extents[layer] = node.Width
			}
			continue
		}
		if node.Height > extents[layer] {
			extents[layer] = node.Height
		}
	}
	return extents, stackOffsets
}

func cumulativeOffsets(extents []float64, gap float64) []float64 {
	offsets := make([]float64, len(extents))
	current := 0.0
	for i, extent := range extents {
		offsets[i] = current
		current += extent + gap
	}
	return offsets
}

func layers(nodes []Node, edges []Edge) map[string]int {
	known := make(map[string]struct{}, len(nodes))
	indegree := make(map[string]int, len(nodes))
	adjacent := make(map[string][]string, len(nodes))
	for _, node := range nodes {
		known[node.ID] = struct{}{}
		indegree[node.ID] = 0
	}
	for _, edge := range edges {
		if _, ok := known[edge.From]; !ok {
			continue
		}
		if _, ok := known[edge.To]; !ok {
			continue
		}
		if edge.From == edge.To {
			continue
		}
		adjacent[edge.From] = append(adjacent[edge.From], edge.To)
		indegree[edge.To]++
	}
	depth := make(map[string]int, len(nodes))
	queue := make([]string, 0, len(nodes))
	for _, node := range nodes {
		if indegree[node.ID] == 0 {
			queue = append(queue, node.ID)
		}
	}
	for len(queue) > 0 {
		id := queue[0]
		queue = queue[1:]
		for _, to := range adjacent[id] {
			if depth[id]+1 > depth[to] {
				depth[to] = depth[id] + 1
			}
			indegree[to]--
			if indegree[to] == 0 {
				queue = append(queue, to)
			}
		}
	}
	for _, node := range nodes {
		if _, ok := depth[node.ID]; !ok {
			depth[node.ID] = 0
		}
	}
	return depth
}
