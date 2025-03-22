// Package car sizes a passenger lift car: the largest floor a rated load may have, how
// many persons it is rated for, and how many will in practice get in at the peak.
//
// The area tables are those of EN 81-20 (tables 6 and 8, the same as in EN 81-1 before
// it). A car may not be roomier than its rated load allows, so that a crowd cannot
// overload it, and its rated persons are the lesser of the load over 75 kg and what its
// area admits.
package car

import (
	"fmt"
	"math"
	"sort"
)

// PersonMass is the mass EN 81-20 counts for one passenger, kg.
const PersonMass = 75.0

// maxArea is EN 81-20 table 6: rated load in kg against the largest available car area in
// square metres. Loads between are interpolated.
var maxArea = [][2]float64{
	{100, 0.37}, {180, 0.58}, {225, 0.70}, {300, 0.90}, {375, 1.10}, {400, 1.17},
	{450, 1.30}, {525, 1.45}, {600, 1.60}, {630, 1.66}, {675, 1.75}, {750, 1.90},
	{800, 2.00}, {825, 2.05}, {900, 2.20}, {975, 2.35}, {1000, 2.40}, {1050, 2.50},
	{1125, 2.65}, {1200, 2.80}, {1250, 2.90}, {1275, 2.95}, {1350, 3.10}, {1425, 3.25},
	{1500, 3.40}, {1600, 3.56}, {2000, 4.20}, {2500, 5.00},
}

// minArea is EN 81-20 table 8: persons against the smallest available car area for them.
var minArea = []float64{
	0, 0.28, 0.49, 0.60, 0.79, 0.98, 1.17, 1.31, 1.45, 1.59, 1.73,
	1.87, 2.01, 2.15, 2.29, 2.43, 2.57, 2.71, 2.85, 2.99, 3.13,
}

// MaxArea is the largest available car area allowed for a rated load. Above 2500 kg each
// further 100 kg allows 0.16 m2 more.
func MaxArea(load float64) (float64, error) {
	if !(load >= maxArea[0][0]) || math.IsInf(load, 0) {
		return 0, fmt.Errorf("rated load %v kg is under the %v kg the tables start at", load, maxArea[0][0])
	}
	last := maxArea[len(maxArea)-1]
	if load >= last[0] {
		return last[1] + 0.16*(load-last[0])/100, nil
	}
	i := sort.Search(len(maxArea), func(i int) bool { return maxArea[i][0] >= load })
	if maxArea[i][0] == load {
		return maxArea[i][1], nil
	}
	lo, hi := maxArea[i-1], maxArea[i]
	return lo[1] + (hi[1]-lo[1])*(load-lo[0])/(hi[0]-lo[0]), nil
}

// MinArea is the smallest available car area for a number of persons. Above 20 each
// further person needs 0.115 m2.
func MinArea(persons int) float64 {
	switch {
	case persons <= 0:
		return 0
	case persons < len(minArea):
		return minArea[persons]
	}
	return minArea[len(minArea)-1] + 0.115*float64(persons-len(minArea)+1)
}

// PersonsForArea is the most persons whose minimum area fits in the given area.
func PersonsForArea(area float64) int {
	n := 0
	for MinArea(n+1) <= area+1e-9 {
		n++
	}
	return n
}

// Car is a passenger lift car.
type Car struct {
	Load float64 // rated load, kg
	// Inside width and depth in metres. Zero takes the largest area the load allows.
	Width, Depth float64
}

// Area is the car's available floor area.
func (c Car) Area() (float64, error) {
	most, err := MaxArea(c.Load)
	if err != nil {
		return 0, err
	}
	if c.Width == 0 && c.Depth == 0 {
		return most, nil
	}
	if !(c.Width > 0) || !(c.Depth > 0) || math.IsInf(c.Width*c.Depth, 0) {
		return 0, fmt.Errorf("car of %v by %v m: give both the width and the depth", c.Width, c.Depth)
	}
	area := c.Width * c.Depth
	if area > most+1e-9 {
		return 0, fmt.Errorf("a car of %.2f m2 is larger than the %.2f m2 EN 81-20 allows for %v kg",
			area, most, c.Load)
	}
	return area, nil
}

// Persons is the car's rated number of passengers: the lesser of the load over 75 kg and
// the persons its area admits.
func (c Car) Persons() (int, error) {
	area, err := c.Area()
	if err != nil {
		return 0, err
	}
	byMass := int(math.Floor(c.Load/PersonMass + 1e-9))
	byArea := PersonsForArea(area)
	if byArea < byMass {
		return byArea, nil
	}
	return byMass, nil
}

// Standard is a common rated load with its usual inside size, after ISO 4190-1.
type Standard struct {
	Load         float64
	Width, Depth float64
	Use          string
}

// Standards lists the common passenger car sizes, smallest first.
var Standards = []Standard{
	{450, 1.00, 1.25, "small residential"},
	{630, 1.10, 1.40, "residential, takes a wheelchair"},
	{800, 1.35, 1.40, "small offices and hotels"},
	{1000, 1.60, 1.40, "offices and hotels"},
	{1275, 2.00, 1.40, "offices"},
	{1350, 2.00, 1.50, "offices"},
	{1600, 2.10, 1.60, "large offices"},
	{1800, 2.35, 1.60, "large offices"},
	{2000, 2.35, 1.70, "high rise offices and shuttles"},
	{2500, 2.35, 2.10, "shuttles and beds"},
}

// StandardFor returns the standard size of a rated load, if there is one.
func StandardFor(load float64) (Standard, bool) {
	for _, s := range Standards {
		if s.Load == load {
			return s, true
		}
	}
	return Standard{}, false
}
