// Package testkit holds what the app's tests share: what is built in, read once, with the day of every test.
// Only test files may import it; the structural guard refuses it anywhere else.
package testkit

import (
	"sync"
	"time"

	"remarkablepro-common/application/leaves"
	"remarkablepro-common/domain/dates"
	"remarkablepro-common/domain/record"
	"remarkablepro-common/testkit"
	"remarkablepro-common/ui/atlas/shots"

	"inkcacao/internal/application"
	"inkcacao/internal/infrastructure/packed"
	"inkcacao/internal/ui/shot"
)

// Held is what is built in, read once.
var Held = sync.OnceValue(Fresh)

// Fresh is what is built in, read again, for a test that changes it.
func Fresh() application.Held {
	h, err := packed.Load()
	if err != nil {
		panic(err) // a build defect, which packed's own test names
	}
	return h
}

// Today is the day of every test.
var Today = dates.Date{Year: 2026, Month: time.December, Day: 26}

// Book is the app over what is built in, with nothing of the reader's own.
var Book = sync.OnceValue(func() *application.Book { return Over(Held(), shot.Written{}) })

// Over is the app with what a reader has written.
func Over(held application.Held, w shot.Written) *application.Book { return on(&Today, held, w) }

// With is the app over what is built in with some entries of the reader's own.
func With(all ...record.Entry) *application.Book { return Over(Held(), shot.Written{All: all}) }

func on(day *dates.Date, held application.Held, w shot.Written) *application.Book {
	return application.New(held, w.Keeps(func() dates.Date { return *day }, &testkit.Log{}), Backwards)
}

// Written is a diary with its copies and how the tablet fails.
type Written = shot.Written

// The numbers of entries of Sample.
const (
	Dark  = shot.Dark
	Batch = shot.Batch
	Blind = shot.Blind
)

// Sample, Tasted and Copied are the diaries that the pictures are drawn over; ByHand is words from a pen.
var (
	Sample = shot.Sample
	Tasted = shot.Tasted
	Copied = shot.Copied
	ByHand = shots.ByHand
)

// Now is Today, as the pictures ask for it.
func Now() dates.Date { return Today }

// Backwards is the order that chance gives in a test: from the last to the first.
func Backwards(n int) []int {
	out := make([]int, n)
	for i := range out {
		out[i] = n - 1 - i
	}
	return out
}

// Fronts are the front pages of every day until the first of them comes again: one turn of all that has one.
func Fronts() (out []leaves.Front) {
	day := Today
	b := on(&day, Held(), shot.Written{})
	for {
		f := b.Front()
		if len(out) > 0 && f.Link == out[0].Link {
			return out
		}
		out = append(out, f)
		day = day.AddDays(1)
	}
}
