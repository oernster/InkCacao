package application

import (
	"math"

	"remarkablepro-common/application/leaves"
)

// The fills that mean one thing on every page.
var (
	white      = leaves.Fill{Hue: leaves.White}
	sugarFill  = leaves.Fill{Hue: leaves.White, Pattern: "dots"}
	butterFill = leaves.Fill{Hue: leaves.Yellow}
	massFill   = leaves.Fill{Hue: leaves.Orange, Pattern: "waves"}
	chocoFill  = leaves.Fill{Hue: leaves.Orange, Pattern: "up"}
	waterFill  = leaves.Fill{Hue: leaves.Cyan}
	milkFill   = leaves.Fill{Hue: leaves.Cyan, Pattern: "level"}
	black      = leaves.Fill{Hue: leaves.Black}
)

// filled is a shape through some points with its fill and its edge.
func filled(at [][2]float64, fill leaves.Fill, edge float64) leaves.Poly {
	return leaves.Poly{At: at, Fill: &fill, Edge: edge}
}

// oval is one turned by an angle, as points.
func oval(x, y, wide, tall, turn float64) (out [][2]float64) {
	const points = 40
	for i := range points + 1 {
		a := 2 * math.Pi * float64(i) / points
		dx, dy := wide*math.Cos(a), tall*math.Sin(a)
		out = append(out, [2]float64{x + dx*math.Cos(turn) - dy*math.Sin(turn), y + dx*math.Sin(turn) + dy*math.Cos(turn)})
	}
	return out
}

// lobed is a ring of ten ribs, as a pod is when it is cut across.
func lobed(x, y, r, dent float64) (out [][2]float64) {
	const points, ribs = 120, 10
	for i := range points + 1 {
		a := 2 * math.Pi * float64(i) / points
		far := r * (1 + dent*math.Cos(ribs*a))
		out = append(out, [2]float64{x + far*math.Cos(a), y + far*math.Sin(a)})
	}
	return out
}

// bent is a line that swings from one point past another to a third.
func bent(a, b, c [2]float64) (out [][2]float64) {
	const steps = 14
	for i := range steps + 1 {
		t := float64(i) / steps
		u := 1 - t
		out = append(out, [2]float64{u*u*a[0] + 2*u*t*b[0] + t*t*c[0], u*u*a[1] + 2*u*t*b[1] + t*t*c[1]})
	}
	return out
}

// arrow is a line that ends in a point, black round its hue; an empty hue is black throughout.
func arrow(at [][2]float64, hue string, wide float64) (out []leaves.Mark) {
	const rim, head = 6, 2.4
	n := len(at)
	a, b := at[n-2], at[n-1]
	long := math.Hypot(b[0]-a[0], b[1]-a[1])
	dx, dy := (b[0]-a[0])/long, (b[1]-a[1])/long
	size := wide * head
	foot := [2]float64{b[0] - dx*size, b[1] - dy*size}
	line := append(append([][2]float64(nil), at[:n-1]...), foot)
	point := [][2]float64{b, {foot[0] - dy*size*.7, foot[1] + dx*size*.7}, {foot[0] + dy*size*.7, foot[1] - dx*size*.7}, b}
	if hue == "" {
		return []leaves.Mark{leaves.Poly{At: line, Edge: wide}, filled(point, black, 1)}
	}
	return []leaves.Mark{leaves.Poly{At: line, Edge: wide + rim}, leaves.Poly{At: line, Edge: wide, Ink: hue}, filled(point, leaves.Fill{Hue: hue}, rim/2)}
}

// across is a value as a bar that lies, with its name before it and its figure behind it.
type across struct {
	name, said string
	value      float64
}

// barred are bars that lie: how much room their names and their figures take, what a whole bar stands for and how
// deep each is at the least and at the most.
type barred struct {
	left, right, top float64
	fill             leaves.Fill
	low, most        int
	weight           float64
}

func (o barred) of(of []across) leaves.Draw {
	const gap, px, drop, edge, deepest = 12, 36, 13, 4, 60
	return leaves.Draw{Low: o.low * len(of), Most: o.most * len(of), Weight: o.weight, What: func(r leaves.Room) (out []leaves.Mark) {
		each, wide := r.H/float64(len(of)), r.W-o.left-o.right
		for i, v := range of {
			y := each * float64(i)
			deep := min(each-gap, deepest)
			mid := y + each/2
			out = append(out, leaves.Text{Words: v.name, Y: mid + drop, Px: px, Looks: leaves.Bold, Room: o.left - gap, Least: 30}, leaves.Box(o.left, mid-deep/2, wide*v.value/o.top, deep, o.fill, edge))
			x := o.left + wide*v.value/o.top + gap
			out = append(out, leaves.Text{Words: v.said, X: x, Y: mid + drop, Px: px, Room: r.W - x, Least: 30})
		}
		return out
	}}
}
