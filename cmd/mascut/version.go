package main

import (
	"context"
	"fmt"
	"os"

	"github.com/wrenlyte/mascut/internal/update"
)

// version is set by scripts/dist/build.sh.
var version = "dev"

func init() {
	register("version", "[--updates on|off]  print the version, and say when a newer one is out", func(args []string) error {
		fs := flags("version")
		updates := fs.String("updates", "", "on or off: look for a newer version once a day (asks GitHub, sends nothing about you)")
		if _, err := parse(fs, args); err != nil {
			return err
		}
		switch *updates {
		case "":
		case "on", "off":
			return update.Turn(*updates == "on")
		default:
			return fmt.Errorf("--updates is on or off")
		}
		fmt.Println("mascut", version)
		// Beside the answer, so scripts that read the version are not disturbed.
		if r := update.Newer(context.Background(), version); r != nil {
			fmt.Fprintf(os.Stderr, "Mascut %s is out: %s\n", r.Version, r.URL)
		}
		return nil
	})
}
