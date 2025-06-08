package cli

import (
	"fmt"

	"github.com/craftbyte-dev/hoistwright/lint"
)

func init() {
	register("lint", command{
		summary: "look building files over for slips that read without error; exit 3 when there are any",
		usage:   "hoistwright lint [--json] <building.json>...",
		run:     runLint,
	})
}

func runLint(e env, args []string) error {
	fs := flags("lint")
	asJSON := fs.Bool("json", false, "write the notes as JSON")
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if len(files) == 0 {
		return usagef("give at least one building file")
	}
	found := 0
	doc := map[string][]lint.Note{}
	for _, path := range files {
		f, _, err := loadFile(path, "")
		if err != nil {
			return err
		}
		notes := lint.Check(*f)
		found += len(notes)
		if *asJSON {
			doc[path] = append([]lint.Note{}, notes...)
			continue
		}
		if len(notes) == 0 {
			fmt.Fprintf(e.stdout, "%s: nothing to look at\n", path)
		}
		for _, n := range notes {
			fmt.Fprintf(e.stdout, "%s: %s: %s\n", path, n.Where, n.Message)
		}
	}
	if *asJSON {
		if err := writeJSON(e, doc); err != nil {
			return err
		}
	}
	if found > 0 {
		return errFindings
	}
	return nil
}
