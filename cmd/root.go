package main

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"

	"github.com/spf13/cobra"
)

func newRoot() *cobra.Command {
	root := &cobra.Command{
		Use:           "gpulse",
		Short:         "Simulate moving GPS entities and stream their positions",
		SilenceUsage:  true,
		SilenceErrors: true,
	}
	root.AddCommand(newRun(), newValidate(), newInit())
	return root
}

func newRun() *cobra.Command {
	o := &options{}
	c := &cobra.Command{
		Use:   "run",
		Short: "Run a simulation",
		Example: `  gpulse run --bbox 49.75,40.35,49.90,40.45 --sink file://test.log --duration 4m
  gpulse run -c myconfig.yaml -n 3400 --speedup max`,
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			engine, counters, err := o.build(c)
			if err != nil {
				return err
			}
			o.summary(c)

			err = engine.Run(c.Context())
			if errors.Is(err, context.Canceled) {
				fmt.Fprintln(c.ErrOrStderr(), "interrupted")
			}

			var failed uint64
			for _, s := range counters {
				fmt.Fprintf(c.ErrOrStderr(), "%s  sent=%d  failed=%d\n", s.name, s.sent, s.failed)
				if s.firstErr != nil {
					fmt.Fprintf(c.ErrOrStderr(), "  first error: %v\n", s.firstErr)
				}
				failed += s.failed
			}

			// Ctrl+C is a normal way to stop; a failed close is not.
			if err != nil && err.Error() != context.Canceled.Error() {
				return err
			}
			if failed > 0 {
				return fmt.Errorf("%d messages were not delivered", failed)
			}
			return nil
		},
	}
	o.addFlags(c)
	return c
}

func newValidate() *cobra.Command {
	o := &options{}
	c := &cobra.Command{
		Use:     "validate",
		Short:   "Check settings without running",
		Example: "  gpulse validate -c myconfig.yaml",
		Args:    cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			if _, _, err := o.build(c); err != nil {
				return err
			}
			o.summary(c)
			fmt.Fprintln(c.OutOrStdout(), "Configuration is valid.")
			return nil
		},
	}
	o.addFlags(c)
	return c
}

const starter = `# gpulse config. Keys match flag names; flags override this file.
bbox: "49.75,40.35,49.90,40.45"   # minLon,minLat,maxLon,maxLat
sink:	
  - file://test.log
entities: 100
# seed: 4558
mover: random
speed-min: 8                      # m/s
speed-max: 30
# start: "2049-03-03T00:00:00Z"
duration: 4m                      # 0 = run until Ctrl+C
tick: 5s
speedup: 1x
# workers: 3
`

func newInit() *cobra.Command {
	var force bool
	c := &cobra.Command{
		Use:   "init [file]",
		Short: "Write a starter config (default gpulse.yaml)",
		Args:  cobra.MaximumNArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			path := "gpulse.yaml"
			if len(args) == 1 {
				path = args[0]
			}
			mode := os.O_WRONLY | os.O_CREATE | os.O_EXCL
			if force {
				mode = os.O_WRONLY | os.O_CREATE | os.O_TRUNC
			}
			f, err := os.OpenFile(path, mode, 0o644)
			if errors.Is(err, os.ErrExist) {
				return fmt.Errorf("%s already exists (use --force to overwrite)", path)
			}
			if err != nil {
				return err
			}
			_, werr := f.WriteString(strings.TrimLeft(starter, "\n"))
			if err := errors.Join(werr, f.Close()); err != nil {
				return err
			}
			fmt.Fprintln(c.OutOrStdout(), "Wrote", path)
			return nil
		},
	}
	c.Flags().BoolVarP(&force, "force", "f", false, "overwrite an existing file")
	return c
}
