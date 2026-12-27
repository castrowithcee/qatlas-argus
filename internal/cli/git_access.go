package cli

import (
	"context"
	"errors"
	"fmt"
	"os"
	"strings"
	"time"

	"github.com/spf13/cobra"
	"golang.org/x/term"

	"github.com/castrowithcee/qatlas-kit/cli"
	"github.com/castrowithcee/qatlas-kit/cobracli"
	"github.com/castrowithcee/qatlas-kit/output"

	"github.com/castrowithcee/qatlas-argus/internal/core"
	"github.com/castrowithcee/qatlas-argus/internal/core/vault"
)

// atTerminal reports whether a person sits at qargus: input and output are a terminal, as for the interface.
// Tests replace it.
var atTerminal = func() bool {
	return term.IsTerminal(int(os.Stdin.Fd())) && term.IsTerminal(int(os.Stdout.Fd()))
}

func newGitAccessCommand(program *cobracli.Program) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "git-access",
		Short: "Add, list and check named Git accesses for private repositories",
		Long: "A Git access names how qargus reaches private repositories of one server over HTTPS: the server, the paths\n" +
			"on it and where its token comes from: a credential helper of Git, or the vault of qargus. It picks the access of\n" +
			"a project on its own, or the one assigned with `qargus project set <name> --git-access <access>`.\n\n" +
			"add, set and remove work only for a person at a terminal, not with --agent. Wherever a command takes an\n" +
			"access, give its ID or its name. See `qargus help private-repositories` for examples and the rules.",
	}
	cmd.AddCommand(newGitAccessAdd(program), newGitAccessList(program), newGitAccessShow(program),
		newGitAccessSet(program), newGitAccessRemove(program), newGitAccessCheck(program))
	return cmd
}

// personOnly refuses a change of the accesses that no person at a terminal asks for.
func personOnly(program *cobracli.Program) error {
	if !program.Agent() && atTerminal() {
		return nil
	}
	return &cli.Failure{Code: output.CodeAdminRequired, Usage: true,
		Message:       "only a person at a terminal can add, change or remove Git accesses",
		NextStep:      "Run the command yourself at a terminal, without --agent.",
		AgentNextStep: "Ask the user to run the command at a terminal; `qargus project set <name> --git-access <access>` assigns one that exists."}
}

func accessFailure(err error) error {
	if errors.Is(err, core.ErrNotFound) {
		return &cli.Failure{Code: output.CodeNotFound, Message: err.Error(), NextStep: "Run `qargus git-access list` to see the Git accesses."}
	}
	if errors.Is(err, vault.ErrWrongPassphrase) {
		return vaultFailure(err)
	}
	return failure(err)
}

// accessFields are one access. The helper is left out unless a person reads the table at a terminal: it is a
// command of its own and may hold a secret.
func accessFields(program *cobracli.Program, a core.GitAccess, stored bool) []output.Field {
	fields := []output.Field{
		{Name: "id", Value: a.ID}, {Name: "name", Value: a.Name}, {Name: "comment", Value: a.Comment},
		{Name: "server", Value: a.Server}, {Name: "paths", Value: strings.Join(a.Paths, ",")},
		{Name: "address", Value: a.Address}, {Name: "user", Value: a.User}, {Name: "expires", Value: a.Expires},
		{Name: "source", Value: string(a.Source)}, {Name: "token_stored", Value: stored},
		{Name: "created", Value: stamp(a.CreatedAt)},
	}
	if !program.Agent() && program.Format() == output.FormatTable && atTerminal() && a.Helper != "" {
		fields = append(fields, output.Field{Name: "helper", Value: a.Helper})
	}
	return fields
}

func writeAccess(c *cobra.Command, program *cobracli.Program, v *vault.Vault, a core.GitAccess, more ...output.Field) error {
	stored, err := tokenStored(v, a)
	if err != nil {
		return err
	}
	return output.Encode(c.OutOrStdout(), program.Format(),
		output.Object{Fields: append(accessFields(program, a, stored), more...)})
}

// accessFlags are the options that name the settings of an access.
type accessFlags struct {
	name, comment, server, helper, address, user, expires string
	paths                                                 []string
	token                                                 bool
}

func (f *accessFlags) register(cmd *cobra.Command) {
	fl := cmd.Flags()
	fl.StringVar(&f.name, "name", "", "unique name of the access")
	fl.StringVar(&f.comment, "comment", "", "what the access is for")
	fl.StringVar(&f.server, "server", "", "host name as the remotes have it, such as git.example.com")
	fl.StringArrayVar(&f.paths, "path", nil, "owner or repository the access is for, such as acme or customer/shop; repeatable, none means the whole server")
	fl.StringVar(&f.helper, "helper", "", "credential helper, as credential.helper of Git takes it")
	fl.StringVar(&f.address, "address", "", "https://host[:port] where HTTPS differs from the server, such as for another port")
	fl.StringVar(&f.user, "user", "", "user name the helper is asked for")
	fl.StringVar(&f.expires, "expires", "", "day the token expires, as YYYY-MM-DD")
	fl.BoolVar(&f.token, "token", false, "keep the token in the vault; it is typed hidden when asked")
}

// checkToken refuses to name both sources of a token.
func (f *accessFlags) checkToken(c *cobra.Command) error {
	if f.token && c.Flags().Changed("helper") {
		return failure(fmt.Errorf("%w: give either --helper or --token", core.ErrInvalid))
	}
	return nil
}

// pathList is the list --path names; a single empty value means the whole server.
func (f *accessFlags) pathList() []string {
	if len(f.paths) == 1 && f.paths[0] == "" {
		return nil
	}
	return f.paths
}

// change names the settings whose option was given.
func (f *accessFlags) change(c *cobra.Command) (change core.GitAccessChange, any bool) {
	for _, set := range []struct {
		flag  string
		value *string
		to    **string
	}{
		{"name", &f.name, &change.Name}, {"comment", &f.comment, &change.Comment}, {"server", &f.server, &change.Server},
		{"helper", &f.helper, &change.Helper}, {"address", &f.address, &change.Address}, {"user", &f.user, &change.User},
		{"expires", &f.expires, &change.Expires},
	} {
		if c.Flags().Changed(set.flag) {
			*set.to, any = set.value, true
		}
	}
	if c.Flags().Changed("path") {
		paths := f.pathList()
		change.Paths, any = &paths, true
	}
	return change, any
}

func newGitAccessAdd(program *cobracli.Program) *cobra.Command {
	var f accessFlags
	cmd := &cobra.Command{
		Use:   "add --name <name> --server <host> (--helper <helper> | --token) [--path <path>]...",
		Short: "Add a Git access (a person at a terminal)",
		Long: "Add a Git access. --name, --server and either --helper or --token are needed. --token asks for the\n" +
			"token hidden and keeps it in the vault, which the first token creates. See `qargus help\n" +
			"private-repositories` for examples and the choice between both.",
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			if err := personOnly(program); err != nil {
				return err
			}
			if err := f.checkToken(c); err != nil {
				return err
			}
			return withStore(func(s *core.Store) error {
				if f.token {
					return addWithToken(c, program, s, &f)
				}
				a, err := s.AddGitAccess(c.Context(), core.GitAccess{Name: f.name, Comment: f.comment, Server: f.server,
					Paths: f.pathList(), Helper: f.helper, Address: f.address, User: f.user, Expires: f.expires})
				if err != nil {
					return accessFailure(err)
				}
				return writeAccess(c, program, vault.New(s.Dir()), a)
			})
		},
	}
	f.register(cmd)
	return cmd
}

func newGitAccessSet(program *cobracli.Program) *cobra.Command {
	var f accessFlags
	var remove bool
	cmd := &cobra.Command{
		Use:   "set <access> [--name <name>] [--server <host>] [--helper <helper> | --token] [--path <path>]...",
		Short: "Change a Git access (a person at a terminal)",
		Long: "Change the named settings of the access; its ID and the projects it is assigned to stay. --path replaces the\n" +
			"whole list, --path \"\" removes it; an empty --comment, --address, --user or --expires clears that setting.\n\n" +
			"--token asks for a token and keeps it in the vault, in place of an earlier one or of the credential helper.\n" +
			"--helper goes back to a helper and takes the token out of the vault. --remove-token takes the token out and\n" +
			"changes nothing else; the access then needs a new one.",
		Args: cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			if err := personOnly(program); err != nil {
				return err
			}
			change, any := f.change(c)
			if err := f.checkToken(c); err != nil {
				return err
			}
			switch {
			case remove && (any || f.token):
				return failure(fmt.Errorf("%w: --remove-token goes with no other option", core.ErrInvalid))
			case !any && !f.token && !remove:
				return failure(fmt.Errorf("%w: nothing to set; give at least one option", core.ErrInvalid))
			}
			return withStore(func(s *core.Store) error {
				switch {
				case remove:
					return removeToken(c, program, s, args[0])
				case f.token:
					return setWithToken(c, program, s, args[0], change)
				}
				return setWithoutToken(c, program, s, args[0], change)
			})
		},
	}
	f.register(cmd)
	cmd.Flags().BoolVar(&remove, "remove-token", false, "take the token of the access out of the vault")
	return cmd
}

func newGitAccessList(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:   "list",
		Short: "List the Git accesses",
		Long: "List the Git accesses by name. source is helper or vault, token_stored says whether the vault holds a token;\n" +
			"no command shows it. days_left counts the days until the token expires, negative after that.",
		Args: cobra.NoArgs,
		RunE: func(c *cobra.Command, _ []string) error {
			return withStore(func(s *core.Store) error {
				all, err := s.GitAccesses(c.Context())
				if err != nil {
					return err
				}
				v := vault.New(s.Dir())
				rows := make([]output.Row, len(all))
				for i, a := range all {
					stored, err := tokenStored(v, a)
					if err != nil {
						return err
					}
					rows[i] = output.Row{"source": string(a.Source), "token_stored": stored, "id": a.ID, "name": a.Name, "server": a.Server, "paths": strings.Join(a.Paths, ","),
						"address": a.Address, "user": a.User, "expires": a.Expires, "comment": a.Comment}
					if days, ok := a.DaysLeft(time.Now()); ok {
						rows[i]["days_left"] = int64(days)
					}
				}
				return output.Encode(c.OutOrStdout(), program.Format(), output.Collection{
					Columns: []string{"id", "name", "server", "paths", "source", "token_stored", "address", "user", "expires", "days_left",
						"comment"}, Rows: rows})
			})
		},
	}
}

func newGitAccessShow(program *cobracli.Program) *cobra.Command {
	return &cobra.Command{
		Use:   "show <access>",
		Short: "Show a Git access",
		Long: "Show a Git access. The credential helper appears only in the table a person reads at a terminal. A token\n" +
			"in the vault never appears.",
		Args: cobra.ExactArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			return withStore(func(s *core.Store) error {
				a, err := s.FindGitAccess(c.Context(), args[0])
				if err != nil {
					return accessFailure(err)
				}
				return writeAccess(c, program, vault.New(s.Dir()), a)
			})
		},
	}
}

func newGitAccessRemove(program *cobracli.Program) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "remove <access>",
		Short: "Remove a Git access (a person at a terminal)",
		Long: "Remove the access and take it off the projects it is assigned to. The question names the projects that use\n" +
			"it, assigned or found by their remote. A token in the vault is deleted with it, which asks for the passphrase;\n" +
			"a token in your credential helper stays.",
		Args: cobra.ExactArgs(1),
	}
	gate := program.AddGate(cmd, cobracli.Gates{Question: true})
	cmd.RunE = func(c *cobra.Command, args []string) error {
		if err := personOnly(program); err != nil {
			return err
		}
		return withStore(func(s *core.Store) error {
			a, err := s.FindGitAccess(c.Context(), args[0])
			if err != nil {
				return accessFailure(err)
			}
			used, err := s.GitAccessProjects(c.Context(), a.ID)
			if err != nil {
				return err
			}
			question := fmt.Sprintf("Remove the Git access %q? No project uses it.", a.Name)
			if len(used) > 0 {
				question = fmt.Sprintf("Remove the Git access %q? These projects use it: %s.", a.Name, projectNames(used))
			}
			v := vault.New(s.Dir())
			stored, err := tokenStored(v, a)
			if err != nil {
				return err
			}
			if stored {
				question += " Its token in the vault is deleted with it."
			}
			return gate.Run(cobracli.Request{Question: question}, func() error {
				passphrase, err := askPassphraseForToken(c, v, a.ID)
				if err != nil {
					return err
				}
				_, used, err := v.RemoveGitAccess(c.Context(), s, a.ID, passphrase)
				if errors.Is(err, vault.ErrStored) {
					err = keptFailure(c.ErrOrStderr(), err)
				}
				if err != nil {
					return accessFailure(err)
				}
				return output.Encode(c.OutOrStdout(), program.Format(), output.Object{Fields: []output.Field{
					{Name: "removed", Value: a.Name}, {Name: "id", Value: a.ID}, {Name: "projects", Value: projectNames(used)}}})
			})
		})
	}
	return cmd
}

func projectNames(projects []core.Project) string {
	names := make([]string, len(projects))
	for i, p := range projects {
		names[i] = p.Name
	}
	return strings.Join(names, ", ")
}

func newGitAccessCheck(program *cobracli.Program) *cobra.Command {
	var project string
	cmd := &cobra.Command{
		Use:   "check <access> | check --project <name>",
		Short: "Try which projects a Git access reaches, or which accesses reach a project",
		Long: "Ask the server, without changing anything. With an access, every project on its server is asked for,\n" +
			"whatever the paths of the access. With --project, every access of the server of the project is tried: those\n" +
			"that reach it are the ones to assign. used marks the access the project uses now. A repository that is not\n" +
			"reached is a result, not a failure of the command.",
		Args: cobra.MaximumNArgs(1),
		RunE: func(c *cobra.Command, args []string) error {
			if (len(args) == 1) == c.Flags().Changed("project") {
				return failure(fmt.Errorf("%w: give either an access or --project <name>", core.ErrInvalid))
			}
			return withStore(func(s *core.Store) error {
				var all []core.GitAccessReach
				var err error
				if len(args) == 1 {
					if all, err = s.CheckGitAccess(c.Context(), args[0]); err != nil {
						return accessFailure(err)
					}
				} else if all, err = s.CheckProjectGitAccess(c.Context(), project); err != nil {
					return failure(err)
				}
				rows := make([]output.Row, len(all))
				for i, r := range all {
					rows[i] = output.Row{"id": r.Access.ID, "access": r.Access.Name, "project": r.Project.Name, "url": r.URL,
						"reached": r.Reached, "used": r.Used, "problem": r.Problem}
				}
				return output.Encode(c.OutOrStdout(), program.Format(), output.Collection{
					Columns: []string{"id", "access", "project", "url", "reached", "used", "problem"}, Rows: rows})
			})
		},
	}
	cmd.Flags().StringVar(&project, "project", "", "try the accesses of the server of this project")
	return cmd
}

// selectionFields say which Git access a project uses and why.
func selectionFields(g core.GitSelection) []output.Field {
	return []output.Field{
		{Name: "git_access_state", Value: string(g.State)}, {Name: "git_access_id", Value: g.Access.ID},
		{Name: "git_access_name", Value: g.Access.Name}, {Name: "git_access_reason", Value: g.Reason()},
	}
}

// gitAccessStep assigns the access of `project set` and reports the choice that follows from it.
func gitAccessStep(ctx context.Context, name, ref string, given bool) setStep {
	var chosen core.GitSelection
	return setStep{given,
		func(s *core.Store) (core.Project, error) {
			p, err := s.SetGitAccess(ctx, name, ref)
			if err == nil {
				chosen, err = s.GitAccessFor(ctx, p)
			}
			return p, err
		},
		func(core.Project) []output.Field {
			fields := selectionFields(chosen)
			if problem := chosen.Problem(); problem != nil {
				fields = append(fields, output.Field{Name: "git_access_problem", Value: problem.Error()})
			}
			return fields
		}}
}
