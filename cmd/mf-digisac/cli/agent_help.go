package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// audience answers the question an agent has about a command: may I run it
// without being asked?
type audience string

const (
	// audienceReadOnly only reads. An agent may run it unprompted.
	audienceReadOnly audience = "read-only"
	// audienceTaskDriven writes something, such as a local file. An agent runs
	// it when its task needs it, never speculatively.
	audienceTaskDriven audience = "task-driven"
	// audienceUserOwned belongs to the human. An agent suggests it and never
	// runs it.
	audienceUserOwned audience = "user-owned"
)

// classification is what agent-help knows about one command: its audience,
// and whether the bare listing shows it.
type classification struct {
	audience audience
	listed   bool
}

// agentHelpTables holds the hand-written policy agent-help renders the
// command tree with.
type agentHelpTables struct {
	// classes is keyed by command path below the root ("auth login"). A
	// command missing from it is user-owned and unlisted.
	classes map[string]classification
	// guidance is agent-only advice keyed by command path, inherited by the
	// children. It stays out of cobra's Long, which is human help.
	guidance map[string]string
}

// commandClasses is the one classification table. A test fails when a command
// of the tree is missing from it.
var commandClasses = map[string]classification{
	"version":     {audienceReadOnly, false},
	"agent-help":  {audienceReadOnly, false},
	"auth":        {audienceUserOwned, false},
	"auth login":  {audienceUserOwned, false},
	"auth status": {audienceUserOwned, false},
	"auth logout": {audienceUserOwned, false},
}

// commandGuidance is the hand-written, agent-only advice.
var commandGuidance = map[string]string{
	"auth": "Suggest `digisac auth login` to the user when credentials are missing or\n" +
		"rejected; never run auth commands yourself, and never read the saved token.",
}

// agentHelpOverview is the only fixed prose of the bare listing.
const agentHelpOverview = `%[1]s is a read-only CLI over the Digisac API. It is the source of truth
for its own usage: read its commands and flags here, never guess them.
Never call the Digisac API directly and never read the saved token.
`

func newAgentHelpCmd() *cobra.Command {
	return newAgentHelpCmdWith(agentHelpTables{classes: commandClasses, guidance: commandGuidance})
}

func newAgentHelpCmdWith(tables agentHelpTables) *cobra.Command {
	return &cobra.Command{
		Use:   "agent-help [<noun> [verb]]",
		Short: "Print how to use this CLI, for AI agents",
		Long: `Print how to use this CLI, generated from its command tree: what each
command is for, whether an agent may run it unprompted, and the error codes.
Text by default, on a terminal or not; --json prints the structured form.`,
		Example: `  # The map of the commands and the error codes
  digisac agent-help

  # One command's flags and examples
  digisac agent-help auth login

  # The same, structured
  digisac agent-help auth login --json`,
		Args: usageArgs(cobra.MaximumNArgs(2)),
		RunE: func(cmd *cobra.Command, args []string) error {
			target, err := resolve(cmd.Root(), args)
			if err != nil {
				return err
			}
			if f := cmd.Flags().Lookup("json"); f != nil && f.Value.String() == "true" {
				if target.HasParent() {
					return printJSON(cmd.OutOrStdout(), tables.commandJSON(target))
				}
				return printJSON(cmd.OutOrStdout(), tables.topJSON(target))
			}
			out := tables.renderTop(target)
			if target.HasParent() {
				out = tables.renderCommand(target)
			}
			if _, err := fmt.Fprint(cmd.OutOrStdout(), out); err != nil {
				return fmt.Errorf("write agent-help: %w", err)
			}
			return nil
		},
	}
}

// resolve finds the command args name below root, among the ones agent-help
// advertises. An unknown name is a usage error.
func resolve(root *cobra.Command, args []string) (*cobra.Command, error) {
	target := root
	for _, name := range args {
		var next *cobra.Command
		for _, sub := range advertised(target) {
			if sub.Name() == name {
				next = sub
			}
		}
		if next == nil {
			return nil, &usageError{err: fmt.Errorf(
				"unknown command %q; run `%s agent-help` for the list of commands", name, root.DisplayName())}
		}
		target = next
	}
	return target, nil
}

// commandPath is cmd's path below the root, the key of the tables.
func commandPath(cmd *cobra.Command) string {
	var names []string
	for c := cmd; c.HasParent(); c = c.Parent() {
		names = append([]string{c.Name()}, names...)
	}
	return strings.Join(names, " ")
}

func (t agentHelpTables) classify(cmd *cobra.Command) classification {
	if c, ok := t.classes[commandPath(cmd)]; ok {
		return c
	}
	return classification{audience: audienceUserOwned}
}

// guidanceFor joins the guidance of cmd and its ancestors, outermost first.
func (t agentHelpTables) guidanceFor(cmd *cobra.Command) string {
	var parts []string
	for c := cmd; c.HasParent(); c = c.Parent() {
		if g := t.guidance[commandPath(c)]; g != "" {
			parts = append([]string{g}, parts...)
		}
	}
	return strings.Join(parts, "\n\n")
}

// audienceNote is cmd's audience in one clause. A noun with both read-only
// verbs and verbs that are not names only the latter: "read-only except:
// download", so it stays on one line however many verbs it has. An
// unclassified verb counts as user-owned, so it is never shown as safe.
//
// A noun with no read-only verb shows its own audience, even when its verbs
// are a mix of task-driven and user-owned: the question the note answers is
// "may I run it unprompted?", and the answer is no for all of them either
// way. The drill-down into each verb gives its own audience.
func (t agentHelpTables) audienceNote(cmd *cobra.Command) string {
	var readOnly, writes []string
	for _, sub := range advertised(cmd) {
		if t.classify(sub).audience == audienceReadOnly {
			readOnly = append(readOnly, sub.Name())
		} else {
			writes = append(writes, sub.Name())
		}
	}
	if len(readOnly) > 0 && len(writes) > 0 {
		return string(audienceReadOnly) + " except: " + strings.Join(writes, ", ")
	}
	return string(t.classify(cmd).audience)
}

// advertised lists the children of cmd that agent-help shows: every one but
// cobra's own help and completion commands and hidden ones.
func advertised(cmd *cobra.Command) []*cobra.Command {
	var out []*cobra.Command
	for _, sub := range cmd.Commands() {
		if sub.Hidden || sub.Name() == "help" || sub.Name() == "completion" {
			continue
		}
		out = append(out, sub)
	}
	return out
}

// footerSections are the footer's groups, in order.
var footerSections = []struct {
	audience audience
	label    string
}{
	{audienceReadOnly, "read-only, safe to run:"},
	{audienceTaskDriven, "when the task needs them:"},
	{audienceUserOwned, "the user's, suggest and don't run:"},
}

func (t agentHelpTables) renderTop(root *cobra.Command) string {
	name := root.DisplayName()
	var b strings.Builder
	fmt.Fprintf(&b, agentHelpOverview, name)

	var listed []*cobra.Command
	width := 0
	rest := map[audience][]string{}
	for _, sub := range advertised(root) {
		c := t.classify(sub)
		if !c.listed {
			rest[c.audience] = append(rest[c.audience], sub.Name())
			continue
		}
		listed = append(listed, sub)
		width = max(width, len(sub.Name()))
	}
	if len(listed) > 0 {
		b.WriteString("\nCommands:\n")
		for _, sub := range listed {
			fmt.Fprintf(&b, "  %-*s  %s\n", width, sub.Name(), sub.Short)
			fmt.Fprintf(&b, "  %-*s  %s\n", width, "", t.audienceNote(sub))
		}
	}
	if len(rest) > 0 {
		fmt.Fprintf(&b, "\nAlso available (%s agent-help <command> for any of these):\n", name)
		for _, s := range footerSections {
			if names := rest[s.audience]; len(names) > 0 {
				fmt.Fprintf(&b, "  %s\n    %s\n", s.label, strings.Join(names, " · "))
			}
		}
	}
	b.WriteString("\nErrors: one JSON line on stderr, {\"error\":{\"code\",\"message\",\"hint\"}}.\n")
	b.WriteString("Branch on code, never on message:\n")
	width = 0
	for _, c := range codes {
		width = max(width, len(c.Code))
	}
	for _, c := range codes {
		fmt.Fprintf(&b, "  %-*s  exit %d  %s\n", width, c.Code, c.Exit, c.Meaning)
	}
	fmt.Fprintf(&b, "\nDrill in for one command's flags and examples: %s agent-help <noun> [verb]\n", name)
	b.WriteString("Add --json for the structured form.\n")
	return b.String()
}

func (t agentHelpTables) renderCommand(cmd *cobra.Command) string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s: %s\n", cmd.CommandPath(), cmd.Short)
	fmt.Fprintf(&b, "Audience: %s\n", t.audienceNote(cmd))
	if long := strings.TrimSpace(cmd.Long); long != "" {
		fmt.Fprintf(&b, "\n%s\n", long)
	}
	if guidance := t.guidanceFor(cmd); guidance != "" {
		fmt.Fprintf(&b, "\nGuidance:\n%s\n", guidance)
	}
	if example := strings.TrimRight(cmd.Example, "\n"); example != "" {
		fmt.Fprintf(&b, "\nExamples:\n%s\n", example)
	}
	if usages := strings.TrimRight(cmd.LocalFlags().FlagUsages(), "\n"); usages != "" {
		fmt.Fprintf(&b, "\nFlags:\n%s\n", usages)
	}
	if usages := strings.TrimRight(cmd.InheritedFlags().FlagUsages(), "\n"); usages != "" {
		fmt.Fprintf(&b, "\nInherited flags:\n%s\n", usages)
	}
	if subs := advertised(cmd); len(subs) > 0 {
		names := make([]string, 0, len(subs))
		for _, sub := range subs {
			names = append(names, sub.Name())
		}
		fmt.Fprintf(&b, "\nSubcommands: %s\n", strings.Join(names, " · "))
		fmt.Fprintf(&b, "Next: %s agent-help %s <verb>\n", cmd.Root().DisplayName(), commandPath(cmd))
	}
	return b.String()
}

// agentHelpTop is what agent-help --json prints.
type agentHelpTop struct {
	Overview string             `json:"overview"`
	Commands []agentHelpEntry   `json:"commands"`
	Errors   []agentHelpErrCode `json:"errors"`
}

// agentHelpEntry is one command in a listing.
type agentHelpEntry struct {
	Name         string `json:"name"`
	Short        string `json:"short"`
	Audience     string `json:"audience"`
	AudienceNote string `json:"audience_note"`
	Listed       bool   `json:"listed"`
}

type agentHelpErrCode struct {
	Code     Code   `json:"code"`
	ExitCode int    `json:"exit_code"`
	Meaning  string `json:"meaning"`
}

// agentHelpCommand is what agent-help <noun> [verb] --json prints.
type agentHelpCommand struct {
	Command        string           `json:"command"`
	Short          string           `json:"short"`
	Long           string           `json:"long"`
	Audience       string           `json:"audience"`
	AudienceNote   string           `json:"audience_note"`
	Guidance       string           `json:"guidance"`
	Examples       string           `json:"examples"`
	Flags          []agentHelpFlag  `json:"flags"`
	InheritedFlags []agentHelpFlag  `json:"inherited_flags"`
	Subcommands    []agentHelpEntry `json:"subcommands"`
}

type agentHelpFlag struct {
	Name      string `json:"name"`
	Shorthand string `json:"shorthand"`
	Type      string `json:"type"`
	Default   string `json:"default"`
	Usage     string `json:"usage"`
}

func (t agentHelpTables) entries(cmd *cobra.Command) []agentHelpEntry {
	out := []agentHelpEntry{}
	for _, sub := range advertised(cmd) {
		c := t.classify(sub)
		out = append(out, agentHelpEntry{
			Name:         sub.Name(),
			Short:        sub.Short,
			Audience:     string(c.audience),
			AudienceNote: t.audienceNote(sub),
			Listed:       c.listed,
		})
	}
	return out
}

func (t agentHelpTables) topJSON(root *cobra.Command) agentHelpTop {
	top := agentHelpTop{
		Overview: fmt.Sprintf(agentHelpOverview, root.DisplayName()),
		Commands: t.entries(root),
		Errors:   []agentHelpErrCode{},
	}
	for _, c := range codes {
		top.Errors = append(top.Errors, agentHelpErrCode{Code: c.Code, ExitCode: c.Exit, Meaning: c.Meaning})
	}
	return top
}

func (t agentHelpTables) commandJSON(cmd *cobra.Command) agentHelpCommand {
	return agentHelpCommand{
		Command:        cmd.CommandPath(),
		Short:          cmd.Short,
		Long:           strings.TrimSpace(cmd.Long),
		Audience:       string(t.classify(cmd).audience),
		AudienceNote:   t.audienceNote(cmd),
		Guidance:       t.guidanceFor(cmd),
		Examples:       strings.TrimRight(cmd.Example, "\n"),
		Flags:          flagsJSON(cmd.LocalFlags()),
		InheritedFlags: flagsJSON(cmd.InheritedFlags()),
		Subcommands:    t.entries(cmd),
	}
}

func flagsJSON(fs *pflag.FlagSet) []agentHelpFlag {
	out := []agentHelpFlag{}
	fs.VisitAll(func(f *pflag.Flag) {
		if f.Hidden {
			return
		}
		out = append(out, agentHelpFlag{
			Name:      f.Name,
			Shorthand: f.Shorthand,
			Type:      f.Value.Type(),
			Default:   f.DefValue,
			Usage:     f.Usage,
		})
	})
	return out
}
