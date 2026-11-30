package cli

import (
	"fmt"
	"strings"

	"github.com/spf13/cobra"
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

// agentHelpOverview is the only fixed prose of the bare listing.
const agentHelpOverview = `%[1]s is a read-only CLI over the Digisac API. It is the source of truth
for its own usage: read its commands and flags here, never guess them.
Never call the Digisac API directly and never read the saved token.
`

func newAgentHelpCmd() *cobra.Command {
	return newAgentHelpCmdWith(agentHelpTables{classes: commandClasses})
}

func newAgentHelpCmdWith(tables agentHelpTables) *cobra.Command {
	return &cobra.Command{
		Use:   "agent-help [<noun> [verb]]",
		Short: "Print how to use this CLI, for AI agents",
		Args:  usageArgs(cobra.MaximumNArgs(2)),
		RunE: func(cmd *cobra.Command, _ []string) error {
			_, err := fmt.Fprint(cmd.OutOrStdout(), tables.renderTop(cmd.Root()))
			if err != nil {
				return fmt.Errorf("write agent-help: %w", err)
			}
			return nil
		},
	}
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

	rest := map[audience][]string{}
	for _, sub := range advertised(root) {
		c := t.classify(sub)
		if !c.listed {
			rest[c.audience] = append(rest[c.audience], sub.Name())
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
	return b.String()
}
