package sim

import (
	"encoding/csv"
	"errors"
	"fmt"
	"io"
	"math"
	"sort"
	"strconv"
	"strings"
)

// ReadPassengers reads a list of journeys, such as a survey of a morning or a log from a
// controller, as CSV with a header naming the columns time, from and to. A time is
// seconds from the start or a clock time such as 08:15:30, from which the first time in
// the file is taken away; floors are named as the building names them. Other columns are
// left alone, and the journeys come back in order of time.
func ReadPassengers(r io.Reader, floors []Floor) ([]Passenger, error) {
	index := map[string]int{}
	for i, f := range floors {
		index[strings.ToLower(f.Name)] = i
	}
	cr := csv.NewReader(r)
	cr.FieldsPerRecord = -1
	cr.TrimLeadingSpace = true
	header, err := cr.Read()
	if errors.Is(err, io.EOF) {
		return nil, errors.New("the file is empty")
	}
	if err != nil {
		return nil, err
	}
	col := map[string]int{}
	for i, h := range header {
		col[strings.ToLower(strings.TrimSpace(strings.TrimPrefix(h, "\ufeff")))] = i
	}
	for _, need := range []string{"time", "from", "to"} {
		if _, ok := col[need]; !ok {
			return nil, fmt.Errorf("line 1: the header needs a %s column", need)
		}
	}
	type row struct {
		t        float64
		clock    bool
		from, to int
	}
	var rows []row
	for line := 2; ; line++ {
		rec, err := cr.Read()
		if errors.Is(err, io.EOF) {
			break
		}
		if err != nil {
			return nil, err
		}
		if len(rec) == 1 && strings.TrimSpace(rec[0]) == "" {
			continue
		}
		cell := func(name string) string {
			if i := col[name]; i < len(rec) {
				return strings.TrimSpace(rec[i])
			}
			return ""
		}
		t, clock, err := readTime(cell("time"))
		if err != nil {
			return nil, fmt.Errorf("line %d: time %v", line, err)
		}
		from, ok := index[strings.ToLower(cell("from"))]
		if !ok {
			return nil, fmt.Errorf("line %d: from %q is not a floor the group serves", line, cell("from"))
		}
		to, ok := index[strings.ToLower(cell("to"))]
		if !ok {
			return nil, fmt.Errorf("line %d: to %q is not a floor the group serves", line, cell("to"))
		}
		if from == to {
			return nil, fmt.Errorf("line %d: a journey from %s to itself", line, cell("from"))
		}
		if len(rows) > 0 && rows[0].clock != clock {
			return nil, fmt.Errorf("line %d: mixes clock times with seconds", line)
		}
		rows = append(rows, row{t, clock, from, to})
	}
	if len(rows) == 0 {
		return nil, errors.New("the file has no journeys")
	}
	sort.SliceStable(rows, func(i, j int) bool { return rows[i].t < rows[j].t })
	start := 0.0
	if rows[0].clock {
		start = rows[0].t
	}
	out := make([]Passenger, len(rows))
	for i, r := range rows {
		out[i] = Passenger{ID: i, Arrive: r.t - start, From: r.from, To: r.to, Board: -1, Alight: -1, Entered: -1, Car: -1}
	}
	return out, nil
}

// readTime reads seconds or a clock time of hours, minutes and perhaps seconds, and says
// which it was.
func readTime(s string) (float64, bool, error) {
	if s == "" {
		return 0, false, errors.New("is empty")
	}
	if !strings.Contains(s, ":") {
		v, err := strconv.ParseFloat(s, 64)
		if err != nil || v < 0 || math.IsInf(v, 0) || math.IsNaN(v) {
			return 0, false, fmt.Errorf("%q is not a number of seconds", s)
		}
		return v, false, nil
	}
	parts := strings.Split(s, ":")
	if len(parts) > 3 {
		return 0, true, fmt.Errorf("%q is not a clock time", s)
	}
	total := 0.0
	limits := []float64{24, 60, 60}
	for i, p := range parts {
		v, err := strconv.ParseFloat(p, 64)
		if err != nil || v < 0 || v >= limits[i] || (i < len(parts)-1 && v != math.Trunc(v)) {
			return 0, true, fmt.Errorf("%q is not a clock time", s)
		}
		total = total*60 + v
	}
	if len(parts) == 2 {
		total *= 60
	}
	return total, true, nil
}
