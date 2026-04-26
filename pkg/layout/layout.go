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

func Positions(ids []string, direction Direction) map[string]Point {
	positions := make(map[string]Point, len(ids))
	for i, id := range ids {
		switch direction {
		case TopToBottom:
			positions[id] = Point{X: 0, Y: float64(i) * 160}
		default:
			positions[id] = Point{X: float64(i) * 260, Y: 0}
		}
	}
	return positions
}
