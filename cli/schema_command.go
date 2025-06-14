package cli

import "github.com/craftbyte-dev/hoistwright/config"

func init() {
	register("schema", command{
		summary: "write a JSON Schema of the building file, for editors that check as you type",
		usage:   "hoistwright schema",
		run:     runSchema,
	})
}

func runSchema(e env, args []string) error {
	fs := flags("schema")
	files, err := manyFiles(fs, args)
	if err != nil {
		return err
	}
	if len(files) > 0 {
		return usagef("the schema command takes no file")
	}
	return writeJSON(e, config.Schema())
}
