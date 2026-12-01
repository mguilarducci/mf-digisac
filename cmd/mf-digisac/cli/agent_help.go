package cli

import (
	"fmt"
	"regexp"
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
	"contacts":          {audienceReadOnly, true},
	"contacts list":     {audienceReadOnly, true},
	"contacts get":      {audienceReadOnly, true},
	"timeline":          {audienceReadOnly, true},
	"timeline list":     {audienceReadOnly, true},
	"messages":          {audienceReadOnly, true},
	"messages list":     {audienceReadOnly, true},
	"messages get":      {audienceReadOnly, true},
	"messages download": {audienceTaskDriven, true},
	"comments":          {audienceReadOnly, true},
	"comments list":     {audienceReadOnly, true},
	"comments get":      {audienceReadOnly, true},
	"events":            {audienceReadOnly, true},
	"events list":       {audienceReadOnly, true},
	"events get":        {audienceReadOnly, true},
	"version":           {audienceReadOnly, false},
	"agent-help":        {audienceReadOnly, false},
	"auth":              {audienceUserOwned, false},
	"auth login":        {audienceUserOwned, false},
	"auth status":       {audienceUserOwned, false},
	"auth logout":       {audienceUserOwned, false},
}

// commandGuidance is the hand-written, agent-only advice.
var commandGuidance = map[string]string{
	"timeline": "Read a conversation with `mf-digisac timeline list`: one call per page gives\n" +
		"its Messages, Comments and Events in time order. Switch on kind; use\n" +
		"`messages`, `comments` or `events` only to skip the kinds you don't need, and\n" +
		"`get` for every field of one item.",
	"messages": "A reaction is a Message of type reaction: attach it to the Message in its\n" +
		"reaction_parent_message. has_reaction tells when `mf-digisac messages get <id>`\n" +
		"is worth a call to see who reacted. In a group, contact is the group and\n" +
		"author the member who wrote.",
	"messages download": "A File's URL is signed and expires: download it promptly, in the\n" +
		"task that needs it, instead of saving the Message id to download later.\n" +
		"It writes one local file; run it only when the task needs the File.",
	"auth": "Suggest `mf-digisac auth login` to the user when credentials are missing or\n" +
		"rejected; never run auth commands yourself, and never read the saved token.",
}

// agentHelpOverview is the only fixed prose of the bare listing.
const agentHelpOverview = `%[1]s is a read-only CLI over the Digisac API. It is the source of truth
for its own usage: read its commands and flags here, never guess them.
Never call the Digisac API directly and never read the saved token.
Read a conversation with ` + "`%[1]s timeline list`" + `: its Messages, Comments and
Events in time order (see ` + "`%[1]s agent-help timeline`" + `).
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
  mf-digisac agent-help

  # One command's flags and examples
  mf-digisac agent-help auth login

  # The same, structured
  mf-digisac agent-help auth login --json`,
		Args: usageArgs(cobra.MaximumNArgs(2)),
		RunE: func(cmd *cobra.Command, args []string) error {
			target, err := resolve(cmd.Root(), args)
			if err != nil {
				return err
			}
			// One model per page; the text and --json both render it, so the
			// two forms cannot drift apart.
			var page interface{ text() string } = tables.top(target)
			if target.HasParent() {
				page = tables.command(target)
			}
			if f := cmd.Flags().Lookup("json"); f != nil && f.Value.String() == "true" {
				return printJSON(cmd.OutOrStdout(), page)
			}
			if _, err := fmt.Fprint(cmd.OutOrStdout(), page.text()); err != nil {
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
	verbs := t.verbsNote(cmd)
	// An unclassified noun is user-owned whatever its verbs are: its note
	// keeps that audience and summarizes the verbs apart.
	if _, classified := t.classes[commandPath(cmd)]; !classified && verbs != "" {
		return string(audienceUserOwned) + "; verbs: " + verbs
	}
	if verbs != "" {
		return verbs
	}
	return string(t.classify(cmd).audience)
}

// verbsNote is "read-only except: <verbs>" for a noun with both read-only
// verbs and verbs that are not, else "".
func (t agentHelpTables) verbsNote(cmd *cobra.Command) string {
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
	return ""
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

// agentHelpTop is the bare agent-help page.
type agentHelpTop struct {
	Overview    string             `json:"overview"`
	Commands    []agentHelpEntry   `json:"commands"`
	ErrorOutput agentHelpErrOutput `json:"error_output"`
	Errors      []agentHelpErrCode `json:"errors"`
	// root is the root's display name, for the drill-in lines of the text.
	root string
}

// agentHelpEntry is one command in a listing.
type agentHelpEntry struct {
	Name         string `json:"name"`
	Short        string `json:"short"`
	Audience     string `json:"audience"`
	AudienceNote string `json:"audience_note"`
	Listed       bool   `json:"listed"`
}

// agentHelpErrOutput is how a failure is reported: where, in what shape,
// and which field to branch on.
type agentHelpErrOutput struct {
	Stream   string `json:"stream"`
	Envelope string `json:"envelope"`
	BranchOn string `json:"branch_on"`
}

// errorOutput is the error contract main keeps (ADR 0002).
var errorOutput = agentHelpErrOutput{
	Stream:   "stderr",
	Envelope: `{"error":{"code","message","hint"}}`,
	BranchOn: "code",
}

type agentHelpErrCode struct {
	Code     Code   `json:"code"`
	ExitCode int    `json:"exit_code"`
	Meaning  string `json:"meaning"`
}

// agentHelpCommand is the agent-help page of one command.
type agentHelpCommand struct {
	Command        string           `json:"command"`
	Path           string           `json:"path"`
	Short          string           `json:"short"`
	Long           string           `json:"long"`
	Audience       string           `json:"audience"`
	AudienceNote   string           `json:"audience_note"`
	Guidance       string           `json:"guidance"`
	Examples       string           `json:"examples"`
	Flags          []agentHelpFlag  `json:"flags"`
	InheritedFlags []agentHelpFlag  `json:"inherited_flags"`
	Subcommands    []agentHelpEntry `json:"subcommands"`
	// root is the root's display name, for the drill-in line of the text.
	root string
}

type agentHelpFlag struct {
	Name      string `json:"name"`
	Shorthand string `json:"shorthand"`
	Type      string `json:"type"`
	// Arg is the argument's placeholder as --help shows it: the usage's
	// `backticked` word, else the type; empty for a bool.
	Arg     string `json:"arg"`
	Default string `json:"default"`
	Usage   string `json:"usage"`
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

func (t agentHelpTables) top(root *cobra.Command) agentHelpTop {
	top := agentHelpTop{
		Overview:    fmt.Sprintf(agentHelpOverview, root.DisplayName()),
		Commands:    t.entries(root),
		ErrorOutput: errorOutput,
		Errors:      []agentHelpErrCode{},
		root:        root.DisplayName(),
	}
	for _, c := range codes {
		top.Errors = append(top.Errors, agentHelpErrCode{Code: c.Code, ExitCode: c.Exit, Meaning: runAs(c.Meaning, root.DisplayName())})
	}
	return top
}

func (t agentHelpTables) command(cmd *cobra.Command) agentHelpCommand {
	// cobra adds -h/--help to a command only when it executes it: add it
	// here, so every command lists it as agent-help agent-help does.
	cmd.InitDefaultHelpFlag()
	return agentHelpCommand{
		Command:        cmd.CommandPath(),
		Path:           commandPath(cmd),
		Short:          cmd.Short,
		Long:           strings.TrimSpace(cmd.Long),
		Audience:       string(t.classify(cmd).audience),
		AudienceNote:   t.audienceNote(cmd),
		Guidance:       runAs(t.guidanceFor(cmd), cmd.Root().DisplayName()),
		Examples:       runAs(strings.TrimRight(cmd.Example, "\n"), cmd.Root().DisplayName()),
		Flags:          flagList(cmd.LocalFlags()),
		InheritedFlags: flagList(cmd.InheritedFlags()),
		Subcommands:    t.entries(cmd),
		root:           cmd.Root().DisplayName(),
	}
}

// commandRun is a run of the command as examples and guidance write it:
// the executable at the start of a word, then a space.
var commandRun = regexp.MustCompile("(^|[\\s`])" + regexp.QuoteMeta(executable) + " ")

// runAs rewrites every run of the command in text as a run of root, the name
// the overview resolves, so an agent copies the command it can run.
func runAs(text, root string) string {
	return commandRun.ReplaceAllString(text, "${1}"+root+" ")
}

func flagList(fs *pflag.FlagSet) []agentHelpFlag {
	out := []agentHelpFlag{}
	fs.VisitAll(func(f *pflag.Flag) {
		if f.Hidden {
			return
		}
		arg, usage := pflag.UnquoteUsage(f)
		out = append(out, agentHelpFlag{
			Name:      f.Name,
			Shorthand: f.Shorthand,
			Type:      f.Value.Type(),
			Arg:       arg,
			Default:   f.DefValue,
			Usage:     usage,
		})
	})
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

func (p agentHelpTop) text() string {
	var b strings.Builder
	b.WriteString(p.Overview)

	var listed []agentHelpEntry
	width := 0
	rest := map[string][]string{}
	for _, e := range p.Commands {
		if !e.Listed {
			rest[e.Audience] = append(rest[e.Audience], e.Name)
			continue
		}
		listed = append(listed, e)
		width = max(width, len(e.Name))
	}
	if len(listed) > 0 {
		b.WriteString("\nCommands:\n")
		for _, e := range listed {
			fmt.Fprintf(&b, "  %-*s  %s\n", width, e.Name, e.Short)
			fmt.Fprintf(&b, "  %-*s  %s\n", width, "", e.AudienceNote)
		}
	}
	if len(rest) > 0 {
		fmt.Fprintf(&b, "\nAlso available (%s agent-help <command> for any of these):\n", p.root)
		for _, s := range footerSections {
			if names := rest[string(s.audience)]; len(names) > 0 {
				fmt.Fprintf(&b, "  %s\n    %s\n", s.label, strings.Join(names, " · "))
			}
		}
	}
	fmt.Fprintf(&b, "\nErrors: one JSON line on %s, %s.\n", p.ErrorOutput.Stream, p.ErrorOutput.Envelope)
	fmt.Fprintf(&b, "Branch on %s, never on message:\n", p.ErrorOutput.BranchOn)
	width = 0
	for _, e := range p.Errors {
		width = max(width, len(e.Code))
	}
	for _, e := range p.Errors {
		fmt.Fprintf(&b, "  %-*s  exit %d  %s\n", width, e.Code, e.ExitCode, e.Meaning)
	}
	fmt.Fprintf(&b, "\nDrill in for one command's flags and examples: %s agent-help <noun> [verb]\n", p.root)
	b.WriteString("Add --json for the structured form.\n")
	return b.String()
}

func (p agentHelpCommand) text() string {
	var b strings.Builder
	fmt.Fprintf(&b, "%s: %s\n", p.Command, p.Short)
	fmt.Fprintf(&b, "Audience: %s\n", p.AudienceNote)
	if p.Long != "" {
		fmt.Fprintf(&b, "\n%s\n", p.Long)
	}
	if p.Guidance != "" {
		fmt.Fprintf(&b, "\nGuidance:\n%s\n", p.Guidance)
	}
	if p.Examples != "" {
		fmt.Fprintf(&b, "\nExamples:\n%s\n", p.Examples)
	}
	if len(p.Flags) > 0 {
		fmt.Fprintf(&b, "\nFlags:\n%s", flagsText(p.Flags))
	}
	if len(p.InheritedFlags) > 0 {
		fmt.Fprintf(&b, "\nInherited flags:\n%s", flagsText(p.InheritedFlags))
	}
	if len(p.Subcommands) > 0 {
		names := make([]string, 0, len(p.Subcommands))
		for _, e := range p.Subcommands {
			names = append(names, e.Name)
		}
		fmt.Fprintf(&b, "\nSubcommands: %s\n", strings.Join(names, " · "))
		fmt.Fprintf(&b, "Next: %s agent-help %s <verb>\n", p.root, p.Path)
	}
	return b.String()
}

// flagsText prints flags one per line, as cobra's usage does:
// "  -s, --name type   usage (default x)".
func flagsText(flags []agentHelpFlag) string {
	names := make([]string, len(flags))
	width := 0
	for i, f := range flags {
		name := "    --" + f.Name
		if f.Shorthand != "" {
			name = "-" + f.Shorthand + ", --" + f.Name
		}
		if f.Arg != "" {
			name += " " + f.Arg
		}
		names[i] = name
		width = max(width, len(name))
	}
	var b strings.Builder
	for i, f := range flags {
		usage := f.Usage
		if f.Default != "" && f.Default != "false" && f.Default != "[]" {
			usage += fmt.Sprintf(" (default %q)", f.Default)
		}
		fmt.Fprintf(&b, "  %-*s   %s\n", width, names[i], usage)
	}
	return b.String()
}
