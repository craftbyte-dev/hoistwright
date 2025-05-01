package design

import (
	"fmt"
	"math"

	"github.com/craftbyte-dev/hoistwright/criteria"
	"github.com/craftbyte-dev/hoistwright/rtt"
)

// Zoning is a building's floors split into stacked zones, each served from the main
// entrance by its own group: the low rise cars stop at the lower floors, the high rise
// cars run express past them.
type Zoning struct {
	// Bounds are the indexes into the floors of the first floor of each zone after the
	// first.
	Bounds []int
	Zones  []rtt.Zone
	Groups []Option
	Cars   int
}

// score ranks options and zonings: fewest cars, then the least car mass to buy and move,
// then the slowest speed.
func score(cars int, load, speed float64) float64 {
	return float64(cars)*1e6 + float64(cars)*load + speed
}

// Zone finds the split of the floors above the main entrance into the given number of
// zones that needs the fewest cars, every zone meeting the criteria. Each candidate zone
// is searched once and the best split built up a zone at a time.
func Zone(b Brief, floors rtt.Zone, zones int, c criteria.Criteria) (Zoning, error) {
	if err := floors.Check(); err != nil {
		return Zoning{}, err
	}
	n := len(floors)
	if zones < 1 || zones > 4 || zones > n {
		return Zoning{}, fmt.Errorf("%d zones over %d floors: give 1 to 4, and no more than the floors", zones, n)
	}
	// best[i][j] is the best group for floors i to j inclusive
	type cell struct {
		ok    bool
		opt   Option
		score float64
	}
	best := make([][]cell, n)
	for i := range best {
		best[i] = make([]cell, n)
	}
	zoneBest := func(i, j int) (cell, error) {
		if best[i][j].score != 0 {
			return best[i][j], nil
		}
		z := floors[i : j+1]
		var out cell
		if z.Population() == 0 {
			// an empty zone needs no group of its own
			out = cell{ok: true, score: 0}
			best[i][j] = cell{ok: true, score: -1}
			return out, nil
		}
		opts, err := Search(b, z, c)
		if err != nil {
			out = cell{score: math.Inf(1)}
		} else if o, ok := Best(opts); ok {
			out = cell{ok: true, opt: o, score: score(o.Cars, o.Load, o.Speed)}
		} else {
			out = cell{score: math.Inf(1)}
		}
		best[i][j] = out
		return out, nil
	}
	// total[k][j] is the least score covering floors 0 to j with k+1 zones, and from[k][j]
	// where its last zone starts
	total := make([][]float64, zones)
	from := make([][]int, zones)
	for k := range total {
		total[k] = make([]float64, n)
		from[k] = make([]int, n)
		for j := range total[k] {
			total[k][j] = math.Inf(1)
		}
	}
	for j := 0; j < n; j++ {
		cl, err := zoneBest(0, j)
		if err != nil {
			return Zoning{}, err
		}
		if cl.ok {
			total[0][j] = math.Max(cl.score, 0)
		}
	}
	for k := 1; k < zones; k++ {
		for j := k; j < n; j++ {
			for i := k; i <= j; i++ {
				if math.IsInf(total[k-1][i-1], 1) {
					continue
				}
				cl, err := zoneBest(i, j)
				if err != nil {
					return Zoning{}, err
				}
				if !cl.ok {
					continue
				}
				if s := total[k-1][i-1] + math.Max(cl.score, 0); s < total[k][j] {
					total[k][j], from[k][j] = s, i
				}
			}
		}
	}
	if math.IsInf(total[zones-1][n-1], 1) {
		return Zoning{}, fmt.Errorf("no split into %d zones meets the criteria", zones)
	}
	starts := make([]int, zones)
	j := n - 1
	for k := zones - 1; k > 0; k-- {
		starts[k] = from[k][j]
		j = starts[k] - 1
	}
	out := Zoning{Bounds: starts[1:]}
	for k := 0; k < zones; k++ {
		end := n
		if k+1 < zones {
			end = starts[k+1]
		}
		z := floors[starts[k]:end]
		out.Zones = append(out.Zones, z)
		cl, _ := zoneBest(starts[k], end-1)
		out.Groups = append(out.Groups, cl.opt)
		out.Cars += cl.opt.Cars
	}
	return out, nil
}
