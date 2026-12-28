// Package mixed is the arithmetic of what goes into a chocolate: the share that comes from the bean and a
// ganache of chocolate and cream (REQUIREMENTS.md FR-084, FR-085).
package mixed

const hundred = 100

// Bar is what goes into a chocolate, in grams.
type Bar struct{ Mass, Butter, Powder, Sugar, Milk float64 }

// All is what it weighs.
func (b Bar) All() float64 { return b.Mass + b.Butter + b.Powder + b.Sugar + b.Milk }

// Cocoa is how much of it comes from the bean, in percent: mass, butter and powder. False where nothing goes in.
func (b Bar) Cocoa() (float64, bool) {
	all := b.All()
	if all <= 0 {
		return 0, false
	}
	return hundred * (b.Mass + b.Butter + b.Powder) / all, true
}

// Share is a part of the bar in percent; 0 of a bar of nothing.
func (b Bar) Share(part float64) float64 {
	if all := b.All(); all > 0 {
		return hundred * part / all
	}
	return 0
}

// Ganache is chocolate and cream, in grams.
type Ganache struct{ Chocolate, Cream float64 }

// All is what it weighs.
func (g Ganache) All() float64 { return g.Chocolate + g.Cream }

// Whole is a ganache of so many parts of chocolate to one of cream by what it weighs in all.
func Whole(parts, all float64) Ganache {
	return Ganache{Chocolate: all * parts / (parts + 1), Cream: all / (parts + 1)}
}

// WithChocolate is one by the chocolate there is.
func WithChocolate(parts, chocolate float64) Ganache {
	return Ganache{Chocolate: chocolate, Cream: chocolate / parts}
}

// WithCream is one by the cream there is.
func WithCream(parts, cream float64) Ganache {
	return Ganache{Chocolate: cream * parts, Cream: cream}
}
