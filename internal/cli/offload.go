package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"

	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core"
)

func newOffloadCommand(program *cobracli.Program) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "offload",
		Short: "Show and change which recipes run on hosts, and in which order of machines",
		Long: "The offload setting of this machine says which recipes `qargus test run` starts on a host, and the machines\n" +
			"that are tried in turn. A project can deviate (see `qargus project set`). See `qargus help offloading` for the\n" +
			"rules and examples.",
	}
	cmd.AddCommand(newOffloadShow(program), newOffloadSet(program))
	return cmd
}

func encodeOffload(c *cobra.Command, program *cobracli.Program, o core.Offload) error {
	return output.Encode(c.OutOrStdout(), program.Format(), output.Object{Fields: []output.Field{
		{Name: "recipes", Value: strings.Join(o.Patterns, ",")}, {Name: "order", Value: strings.Join(o.Order, ",")},
	}})
}

func newOffloadShow(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:   "show",
		Short: "Show the offload setting of this machine",
		Long: "Show the offload setting of this machine: recipes are the patterns of the recipes that are offloaded, and\n" +
			"order the machines that are tried in turn, hosts and :local for this machine. Both are empty without a setting.",
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			return withStore(func(s *core.Store) error {
				o, err := s.Offload(c.Context())
				if err != nil {
					return err
				}
				return encodeOffload(c, program, o)
			})
		},
	}
}

func newOffloadSet(program *cobracli.Program) *cobra.Command {
	var recipes, order string
	cmd := &cobra.Command{
		Use:   "set [--recipes <patterns>] [--order <machines>]",
		Short: "Change the offload setting of this machine",
		Long: "Change the given values; the other one stays. --recipes is a comma-separated list of recipe names where *\n" +
			"stands for any characters, such as test,test-e2e or \"*\" (quote it for the shell); an empty one\n" +
			"(--recipes \"\") offloads nothing. --order is a comma-separated list of the machines that are tried in turn:\n" +
			"names of hosts (see `qargus host list`) and :local for this machine; an empty one (--order \"\") leaves no\n" +
			"machine, so that offloaded recipes do not start. See `qargus help offloading`.",
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			var change core.OffloadChange
			if c.Flags().Changed("recipes") {
				change.Patterns = &recipes
			}
			if c.Flags().Changed("order") {
				change.Order = &order
			}
			if change.Patterns == nil && change.Order == nil {
				return failure(fmt.Errorf("%w: nothing to set; give --recipes or --order", core.ErrInvalid))
			}
			return withStore(func(s *core.Store) error {
				o, err := s.SetOffload(c.Context(), change)
				if err != nil {
					return failure(err)
				}
				return encodeOffload(c, program, o)
			})
		},
	}
	cmd.Flags().StringVar(&recipes, "recipes", "", "patterns of the recipes that are offloaded, comma-separated (empty offloads nothing)")
	cmd.Flags().StringVar(&order, "order", "", "machines that are tried in turn: hosts and :local, comma-separated (empty leaves none)")
	return cmd
}

// offloadHelp is the part of the help of `project set` about the offload.
const offloadHelp = "--offload-recipes and --offload-order let the project deviate from the offload setting of this machine (see\n" +
	"`qargus help offloading`), each on its own. They take the lists `qargus offload set` takes, but not an empty one:\n" +
	"--offload-never says that no recipe of the project is offloaded, --inherit-offload-recipes and\n" +
	"--inherit-offload-order use the setting of this machine again.\n\n"

// offloadFlags are the options of `project set` for the offload.
type offloadFlags struct {
	recipes, order                      string
	never, inheritRecipes, inheritOrder bool
}

func (f *offloadFlags) register(cmd *cobra.Command) {
	cmd.Flags().StringVar(&f.recipes, "offload-recipes", "", "patterns of the recipes of the project that are offloaded, comma-separated")
	cmd.Flags().StringVar(&f.order, "offload-order", "", "machines the recipes of the project go to: hosts and :local, comma-separated")
	cmd.Flags().BoolVar(&f.never, "offload-never", false, "never offload a recipe of the project")
	cmd.Flags().BoolVar(&f.inheritRecipes, "inherit-offload-recipes", false, "offload the recipes the setting of this machine names")
	cmd.Flags().BoolVar(&f.inheritOrder, "inherit-offload-order", false, "use the order of machines of this machine")
}

// change is what the options ask for, and whether any of them is given.
func (f *offloadFlags) change(cmd *cobra.Command) (core.OffloadChange, bool, error) {
	c := core.OffloadChange{InheritPatterns: f.inheritRecipes, InheritOrder: f.inheritOrder}
	if cmd.Flags().Changed("offload-recipes") {
		if len(core.SplitPatterns(f.recipes)) == 0 {
			return c, false, fmt.Errorf("%w: --offload-recipes needs a pattern; use --offload-never to never offload the project, or --inherit-offload-recipes", core.ErrInvalid)
		}
		c.Patterns = &f.recipes
	}
	if f.never {
		if c.Patterns != nil {
			return c, false, fmt.Errorf("%w: give either --offload-recipes or --offload-never", core.ErrInvalid)
		}
		c.Patterns = new(string)
	}
	if cmd.Flags().Changed("offload-order") {
		if len(core.SplitPatterns(f.order)) == 0 {
			return c, false, fmt.Errorf("%w: --offload-order needs a machine; use --inherit-offload-order for the order of this machine", core.ErrInvalid)
		}
		c.Order = &f.order
	}
	return c, c.Patterns != nil || c.Order != nil || c.InheritPatterns || c.InheritOrder, nil
}

// offloadFields are the deviations of the project: null, in text "inherited", for a value it takes from this machine,
// and an empty list, in text "never" or "none", for one it empties.
func offloadFields(p core.Project, format output.Format) []output.Field {
	data := format == output.FormatJSON || format == output.FormatTOON
	value := func(list *[]string, empty string) any {
		switch {
		case list == nil && data:
			return nil
		case list == nil:
			return "inherited"
		case len(*list) == 0 && !data:
			return empty
		}
		return strings.Join(*list, ",")
	}
	return []output.Field{
		{Name: "offload_recipes", Value: value(p.Offload.Patterns, "never")},
		{Name: "offload_order", Value: value(p.Offload.Order, "none")},
	}
}

// droppedFields name the orders a removed host was taken out of, and say on standard error which of them have no
// machine left. There are none where no order named it.
func droppedFields(c *cobra.Command, s *core.Store, use core.HostUse) ([]output.Field, error) {
	if !use.Device && len(use.Projects) == 0 {
		return nil, nil
	}
	device, err := s.Offload(c.Context())
	if err != nil {
		return nil, err
	}
	deviceEmpty := use.Device && len(device.Order) == 0
	var emptied []string
	for _, name := range use.Projects {
		p, err := s.FindProject(c.Context(), name)
		if err != nil {
			return nil, err
		}
		if o := p.Offload.Order; o != nil && len(*o) == 0 {
			emptied = append(emptied, p.Name)
		}
	}
	warn := func(format string, args ...any) {
		_, _ = fmt.Fprintf(c.ErrOrStderr(), "qargus: "+format+"; offloaded recipes do not start until it has a machine (see `qargus help offloading`)\n", args...)
	}
	if deviceEmpty {
		warn("the order of this machine is empty now")
	}
	for _, name := range emptied {
		warn("the order of the project %s is empty now", name)
	}
	return []output.Field{
		{Name: "dropped_from_device_order", Value: use.Device},
		{Name: "dropped_from_project_orders", Value: strings.Join(use.Projects, ",")},
		{Name: "device_order_empty", Value: deviceEmpty},
		{Name: "empty_project_orders", Value: strings.Join(emptied, ",")},
	}, nil
}
