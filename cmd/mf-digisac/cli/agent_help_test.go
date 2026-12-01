package cli

import (
	"bytes"
	"encoding/json"
	"reflect"
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/spf13/cobra"
)

func TestAgentHelpPrintsOverviewAndFooterByAudience(t *testing.T) {
	stdout, stderr, err := run(t, nil, "", "agent-help")
	if err != nil {
		t.Fatalf("agent-help: %v", err)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
	for _, want := range []string{
		"read-only",
		"Never call the Digisac API directly",
		"never read the saved token",
		"Read a conversation with `mf-digisac timeline list`",
		"read-only, safe to run:\n    agent-help · version\n",
		"the user's, suggest and don't run:\n    auth\n",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout lacks %q:\n%s", want, stdout)
		}
	}
}

// advertisedPaths lists the argv of every command agent-help shows.
func advertisedPaths(cmd *cobra.Command, prefix []string) [][]string {
	var paths [][]string
	for _, sub := range advertised(cmd) {
		path := append(slices.Clone(prefix), sub.Name())
		paths = append(paths, path)
		paths = append(paths, advertisedPaths(sub, path)...)
	}
	return paths
}

func TestEveryCommandIsClassified(t *testing.T) {
	for _, path := range advertisedPaths(NewRootCmd(), nil) {
		key := strings.Join(path, " ")
		if _, ok := commandClasses[key]; !ok {
			t.Errorf("%q is missing from commandClasses", key)
		}
	}
}

func TestAgentHelpForOneCommandPrintsItsFlagsAndExamples(t *testing.T) {
	stdout, _, err := run(t, nil, "", "agent-help", "auth", "login")
	if err != nil {
		t.Fatalf("agent-help auth login: %v", err)
	}
	for _, want := range []string{
		"mf-digisac auth login: Save the Digisac URL and API token",
		"Audience: user-owned",
		"Examples:\n",
		"digisac auth login --url https://acme.digisac.io/api/v1",
		"Flags:\n",
		"--url string",
		"Inherited flags:\n",
		"--json",
	} {
		if !strings.Contains(stdout, want) {
			t.Errorf("stdout lacks %q:\n%s", want, stdout)
		}
	}
}

func TestAgentHelpForAnUnknownCommandIsAUsageError(t *testing.T) {
	cases := map[string][]string{
		"unknown noun":       {"agent-help", "nope"},
		"unknown verb":       {"agent-help", "auth", "nope"},
		"cobra help":         {"agent-help", "help"},
		"verb under a leaf":  {"agent-help", "version", "nope"},
		"too many arguments": {"agent-help", "auth", "login", "nope"},
	}
	for name, args := range cases {
		t.Run(name, func(t *testing.T) {
			got, exit := failure(t, nil, args...)
			if got.Error.Code != "usage_error" || exit != 2 {
				t.Errorf("code = %q, exit = %d, want usage_error, 2", got.Error.Code, exit)
			}
		})
	}
}

func TestAgentHelpGuidanceIsInheritedAndKeptOutOfHelp(t *testing.T) {
	const guidance = "Suggest `mf-digisac auth login` to the user"
	stdout, _, err := run(t, nil, "", "agent-help", "auth", "status")
	if err != nil {
		t.Fatalf("agent-help auth status: %v", err)
	}
	if !strings.Contains(stdout, "Guidance:\n"+guidance) {
		t.Errorf("agent-help auth status lacks the auth guidance:\n%s", stdout)
	}
	help, _, err := run(t, nil, "", "auth", "status", "--help")
	if err != nil {
		t.Fatalf("auth status --help: %v", err)
	}
	if strings.Contains(help, guidance) {
		t.Errorf("--help carries agent-only guidance:\n%s", help)
	}
}

// runAgentHelpOn runs agent-help with tables on a made-up tree: contacts
// (read-only, plus an unclassified verb named purge; list takes --service
// `id`), messages (read-only except download), an unclassified noun named
// files with a read-only verb and an unclassified one, and an unclassified
// noun named secret.
func runAgentHelpOn(t *testing.T, tables agentHelpTables, args ...string) string {
	t.Helper()
	isolate(t, nil)
	leaf := func(name string) *cobra.Command {
		return &cobra.Command{Use: name, Short: name + " short", RunE: func(*cobra.Command, []string) error { return nil }}
	}
	root := &cobra.Command{Use: "digisac", SilenceErrors: true, SilenceUsage: true}
	root.SetFlagErrorFunc(flagError)
	root.PersistentFlags().Bool("json", false, "Print JSON")
	contacts := &cobra.Command{Use: "contacts", Short: "Read Contacts"}
	list := leaf("list")
	list.Flags().String("service", "", "Keep the contacts of the service `id`")
	contacts.AddCommand(list, leaf("get"), leaf("purge"))
	files := &cobra.Command{Use: "files", Short: "Read Files"}
	files.AddCommand(leaf("list"), leaf("purge"))
	messages := &cobra.Command{Use: "messages", Short: "Read Messages"}
	messages.AddCommand(leaf("list"), leaf("get"), leaf("download"))
	root.AddCommand(contacts, messages, files, leaf("secret"), newAgentHelpCmdWith(tables))
	var out bytes.Buffer
	root.SetOut(&out)
	root.SetArgs(append([]string{"agent-help"}, args...))
	if err := root.Execute(); err != nil {
		t.Fatalf("agent-help %v: %v", args, err)
	}
	return out.String()
}

var madeUpClasses = map[string]classification{
	"agent-help":        {audienceReadOnly, false},
	"contacts":          {audienceReadOnly, true},
	"contacts list":     {audienceReadOnly, false},
	"contacts get":      {audienceReadOnly, false},
	"messages":          {audienceReadOnly, true},
	"messages list":     {audienceReadOnly, false},
	"messages get":      {audienceReadOnly, false},
	"messages download": {audienceTaskDriven, false},
	"files list":        {audienceReadOnly, false},
}

func TestAgentHelpListsTheListedCommandsWithTheirAudience(t *testing.T) {
	got := runAgentHelpOn(t, agentHelpTables{classes: madeUpClasses})
	want := "\nCommands:\n" +
		"  contacts  Read Contacts\n" +
		"            read-only except: purge\n" +
		"  messages  Read Messages\n" +
		"            read-only except: download\n"
	if !strings.Contains(got, want) {
		t.Errorf("stdout lacks %q:\n%s", want, got)
	}
}

func TestAnUnclassifiedCommandIsUserOwnedAndUnlisted(t *testing.T) {
	got := runAgentHelpOn(t, agentHelpTables{classes: madeUpClasses})
	if want := "the user's, suggest and don't run:\n    files · secret\n"; !strings.Contains(got, want) {
		t.Errorf("stdout lacks %q:\n%s", want, got)
	}
	if got := runAgentHelpOn(t, agentHelpTables{classes: madeUpClasses}, "secret"); !strings.Contains(got, "Audience: user-owned\n") {
		t.Errorf("agent-help secret lacks the user-owned audience:\n%s", got)
	}
}

func TestAMixedNounShowsItsAudienceOnOneLine(t *testing.T) {
	got := runAgentHelpOn(t, agentHelpTables{classes: madeUpClasses}, "messages")
	if want := "Audience: read-only except: download\n"; !strings.Contains(got, want) {
		t.Errorf("stdout lacks %q:\n%s", want, got)
	}
}

// An unclassified noun is user-owned whatever its verbs are; the note
// summarizes them apart, so a read-only verb doesn't make the noun look safe.
func TestAnUnclassifiedMixedNounKeepsItsUserOwnedAudience(t *testing.T) {
	got := runAgentHelpOn(t, agentHelpTables{classes: madeUpClasses}, "files")
	if want := "Audience: user-owned; verbs: read-only except: purge\n"; !strings.Contains(got, want) {
		t.Errorf("stdout lacks %q:\n%s", want, got)
	}
}

func TestAgentHelpFlagsUseTheirArgumentPlaceholder(t *testing.T) {
	got := runAgentHelpOn(t, agentHelpTables{classes: madeUpClasses}, "contacts", "list")
	if want := "--service id   Keep the contacts of the service id\n"; !strings.Contains(got, want) {
		t.Errorf("stdout lacks %q:\n%s", want, got)
	}
	if strings.Contains(got, "`") {
		t.Errorf("stdout keeps pflag's backticks:\n%s", got)
	}
	var page struct {
		Flags []struct {
			Name  string `json:"name"`
			Arg   string `json:"arg"`
			Usage string `json:"usage"`
		} `json:"flags"`
	}
	if err := json.Unmarshal([]byte(runAgentHelpOn(t, agentHelpTables{classes: madeUpClasses}, "contacts", "list", "--json")), &page); err != nil {
		t.Fatal(err)
	}
	for _, f := range page.Flags {
		if f.Name == "service" && (f.Arg != "id" || f.Usage != "Keep the contacts of the service id") {
			t.Errorf("service flag = %+v, want arg id and the usage without backticks", f)
		}
	}
}

func TestAgentHelpForOneCommandListsItsHelpFlag(t *testing.T) {
	stdout, _, err := run(t, nil, "", "agent-help", "auth", "login", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var page struct {
		Flags []struct {
			Name string `json:"name"`
		} `json:"flags"`
	}
	if err := json.Unmarshal([]byte(stdout), &page); err != nil {
		t.Fatal(err)
	}
	var names []string
	for _, f := range page.Flags {
		names = append(names, f.Name)
	}
	if !slices.Contains(names, "help") {
		t.Errorf("flags = %v, want help among them as in agent-help agent-help", names)
	}
}

func TestAgentHelpJSONCarriesTheErrorContract(t *testing.T) {
	stdout, _, err := run(t, nil, "", "agent-help", "--json")
	if err != nil {
		t.Fatal(err)
	}
	var got struct {
		ErrorOutput struct {
			Stream   string `json:"stream"`
			Envelope string `json:"envelope"`
			BranchOn string `json:"branch_on"`
		} `json:"error_output"`
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatal(err)
	}
	want := struct {
		Stream   string `json:"stream"`
		Envelope string `json:"envelope"`
		BranchOn string `json:"branch_on"`
	}{"stderr", `{"error":{"code","message","hint"}}`, "code"}
	if got.ErrorOutput != want {
		t.Errorf("error_output = %+v, want %+v", got.ErrorOutput, want)
	}
}

func TestAgentHelpListsTheErrorCodesWithTheirExitCodes(t *testing.T) {
	stdout, _, err := run(t, nil, "", "agent-help")
	if err != nil {
		t.Fatalf("agent-help: %v", err)
	}
	for code, exit := range map[string]string{
		"usage_error":         "2",
		"not_authenticated":   "4",
		"token_rejected":      "1",
		"not_found":           "1",
		"no_file":             "1",
		"file_exists":         "1",
		"api_error":           "1",
		"network_error":       "1",
		"unexpected_response": "1",
		"error":               "1",
	} {
		line := regexp.MustCompile(`(?m)^  ` + code + ` +exit ` + exit + `  \S`)
		if !line.MatchString(stdout) {
			t.Errorf("stdout lacks a line for %s, exit %s:\n%s", code, exit, stdout)
		}
	}
}

func TestAgentHelpJSONIsTheStructuredForm(t *testing.T) {
	stdout, stderr, err := run(t, nil, "", "agent-help", "--json")
	if err != nil {
		t.Fatalf("agent-help --json: %v", err)
	}
	if stderr != "" {
		t.Errorf("stderr = %q, want empty", stderr)
	}
	var got struct {
		Overview string `json:"overview"`
		Commands []struct {
			Name     string `json:"name"`
			Audience string `json:"audience"`
			Listed   bool   `json:"listed"`
		} `json:"commands"`
		Errors []struct {
			Code     string `json:"code"`
			ExitCode int    `json:"exit_code"`
		} `json:"errors"`
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("decode stdout %q: %v", stdout, err)
	}
	if !strings.Contains(got.Overview, "Never call the Digisac API directly") {
		t.Errorf("overview = %q", got.Overview)
	}
	type command = struct {
		Name     string `json:"name"`
		Audience string `json:"audience"`
		Listed   bool   `json:"listed"`
	}
	wantCommands := []command{
		{"agent-help", "read-only", false},
		{"auth", "user-owned", false},
		{"comments", "read-only", true},
		{"contacts", "read-only", true},
		{"events", "read-only", true},
		{"messages", "read-only", true},
		{"timeline", "read-only", true},
		{"version", "read-only", false},
	}
	if !reflect.DeepEqual(got.Commands, wantCommands) {
		t.Errorf("commands = %+v, want %+v", got.Commands, wantCommands)
	}
	type code = struct {
		Code     string `json:"code"`
		ExitCode int    `json:"exit_code"`
	}
	wantErrors := []code{
		{"usage_error", 2}, {"not_authenticated", 4}, {"token_rejected", 1}, {"not_found", 1},
		{"no_file", 1}, {"file_exists", 1}, {"api_error", 1}, {"network_error", 1}, {"unexpected_response", 1}, {"error", 1},
	}
	if !reflect.DeepEqual(got.Errors, wantErrors) {
		t.Errorf("errors = %+v, want %+v", got.Errors, wantErrors)
	}
}

func TestAgentHelpJSONForOneCommand(t *testing.T) {
	stdout, _, err := run(t, nil, "", "agent-help", "auth", "login", "--json")
	if err != nil {
		t.Fatalf("agent-help auth login --json: %v", err)
	}
	var got struct {
		Command  string `json:"command"`
		Audience string `json:"audience"`
		Guidance string `json:"guidance"`
		Examples string `json:"examples"`
		Flags    []struct {
			Name string `json:"name"`
			Type string `json:"type"`
		} `json:"flags"`
		InheritedFlags []struct {
			Name string `json:"name"`
		} `json:"inherited_flags"`
	}
	if err := json.Unmarshal([]byte(stdout), &got); err != nil {
		t.Fatalf("decode stdout %q: %v", stdout, err)
	}
	if got.Command != "mf-digisac auth login" || got.Audience != "user-owned" {
		t.Errorf("command, audience = %q, %q, want mf-digisac auth login, user-owned", got.Command, got.Audience)
	}
	if !strings.Contains(got.Guidance, "Suggest `mf-digisac auth login`") {
		t.Errorf("guidance = %q, want the inherited auth guidance", got.Guidance)
	}
	if !strings.Contains(got.Examples, "mf-digisac auth login --url") {
		t.Errorf("examples = %q", got.Examples)
	}
	if len(got.Flags) != 2 || got.Flags[0].Name != "help" || got.Flags[1].Name != "url" || got.Flags[1].Type != "string" {
		t.Errorf("flags = %+v, want help and url (string)", got.Flags)
	}
	if len(got.InheritedFlags) != 1 || got.InheritedFlags[0].Name != "json" {
		t.Errorf("inherited flags = %+v, want only json", got.InheritedFlags)
	}
}

func TestAgentHelpIsTextOffATTY(t *testing.T) {
	for _, args := range [][]string{{"agent-help"}, {"agent-help", "auth"}, {"agent-help", "version"}} {
		t.Run(strings.Join(args, " "), func(t *testing.T) {
			stdout, _, err := run(t, nil, "", args...)
			if err != nil {
				t.Fatalf("%v: %v", args, err)
			}
			if stdout == "" || json.Valid([]byte(stdout)) {
				t.Errorf("stdout = %q, want text", stdout)
			}
		})
	}
}

func TestAnUnclassifiedVerbCountsAsUserOwnedInItsNounsAudience(t *testing.T) {
	got := runAgentHelpOn(t, agentHelpTables{classes: madeUpClasses}, "contacts")
	if want := "Audience: read-only except: purge\n"; !strings.Contains(got, want) {
		t.Errorf("stdout lacks %q:\n%s", want, got)
	}
}

func TestEveryClassifiedOrGuidedPathIsACommand(t *testing.T) {
	inTree := map[string]bool{}
	for _, path := range commandPaths(NewRootCmd(), nil) {
		inTree[strings.Join(path, " ")] = true
	}
	for key := range commandClasses {
		if !inTree[key] {
			t.Errorf("commandClasses has %q, which is not a command", key)
		}
	}
	for key := range commandGuidance {
		if !inTree[key] {
			t.Errorf("commandGuidance has %q, which is not a command", key)
		}
	}
}

// TestEveryLeafCommandHasOneToThreeExamples guards the spec's rule that an
// agent can copy a working call from --help and agent-help. Each example
// opens with a "# " comment line, and runs the command it documents.
func TestEveryLeafCommandHasOneToThreeExamples(t *testing.T) {
	var check func(cmd *cobra.Command)
	check = func(cmd *cobra.Command) {
		subs := advertised(cmd)
		for _, sub := range subs {
			check(sub)
		}
		if len(subs) > 0 || !cmd.HasParent() {
			return
		}
		examples := exampleBlocks(cmd.Example)
		if len(examples) < 1 || len(examples) > 3 {
			t.Errorf("%q has %d examples, want 1 to 3", commandPath(cmd), len(examples))
		}
		call := executable + " " + commandPath(cmd)
		for _, ex := range examples {
			if !strings.Contains(ex, call) {
				t.Errorf("%q example %q runs no %q", commandPath(cmd), ex, call)
			}
		}
	}
	check(NewRootCmd())
}

// exampleBlocks splits an Example into its examples, each from its "# "
// comment line to the next one.
func exampleBlocks(example string) []string {
	var blocks []string
	for _, line := range strings.Split(example, "\n") {
		if strings.HasPrefix(strings.TrimSpace(line), "# ") {
			blocks = append(blocks, "")
		}
		if len(blocks) > 0 {
			blocks[len(blocks)-1] += line + "\n"
		}
	}
	return blocks
}

func TestExampleBlocksNeedACall(t *testing.T) {
	got := exampleBlocks("  # one\n  mf-digisac version\n\n  # only a comment\n")
	if len(got) != 2 || !strings.Contains(got[0], "mf-digisac version") || strings.Contains(got[1], "mf-digisac") {
		t.Errorf("blocks = %q, want a block with the call and one without", got)
	}
}

// Examples and guidance name the command as the overview does: mf-digisac,
// the shipped executable, on its own, mf digisac as an mf plugin
// (MF_PLUGIN_NAME), in text and JSON.
func TestAgentHelpExamplesAndGuidanceUseTheResolvedCommandName(t *testing.T) {
	// runs counts the runs of the command named name in text.
	runs := func(name, text string) int {
		re := regexp.MustCompile("(^|[\\s`(])" + regexp.QuoteMeta(name) + " (contacts|timeline|messages|comments|events|auth|agent-help|version)")
		return len(re.FindAllString(text, -1))
	}
	// wrongRuns counts the runs of the command in text by a name other than
	// root: mf-digisac, mf digisac or a bare digisac.
	wrongRuns := func(root, text string) int {
		hyphen, mf := runs("mf-digisac", text), runs("mf digisac", text)
		byName := map[string]int{"mf-digisac": hyphen, "mf digisac": mf, "digisac": runs("digisac", text) - mf}
		return byName["mf-digisac"] + byName["mf digisac"] + byName["digisac"] - byName[root]
	}
	for name, tc := range map[string]struct {
		env  map[string]string
		root string
	}{
		"standalone": {nil, "mf-digisac"},
		"mf plugin":  {map[string]string{"MF_PLUGIN_NAME": "digisac"}, "mf digisac"},
	} {
		t.Run(name, func(t *testing.T) {
			// The error-code table of the overview tells who runs auth login.
			overview, _, err := run(t, tc.env, "", "agent-help")
			if err != nil {
				t.Fatal(err)
			}
			overviewJSON, _, err := run(t, tc.env, "", "agent-help", "--json")
			if err != nil {
				t.Fatal(err)
			}
			for what, text := range map[string]string{"text": overview, "json": overviewJSON} {
				if !strings.Contains(text, "`"+tc.root+" auth login`") {
					t.Errorf("overview %s lacks `%s auth login` in its error codes:\n%s", what, tc.root, text)
				}
				if wrong := wrongRuns(tc.root, text); wrong != 0 {
					t.Errorf("overview %s runs the command %d times by a name other than %q:\n%s", what, wrong, tc.root, text)
				}
			}
			for _, args := range [][]string{
				{"agent-help", "timeline", "list"},
				{"agent-help", "messages", "get"},
				{"agent-help", "auth", "login"},
				{"agent-help", "agent-help"},
			} {
				stdout, _, err := run(t, tc.env, "", args...)
				if err != nil {
					t.Fatalf("%v: %v", args, err)
				}
				jsonOut, _, err := run(t, tc.env, "", append(args, "--json")...)
				if err != nil {
					t.Fatalf("%v --json: %v", args, err)
				}
				var got struct {
					Guidance string `json:"guidance"`
					Examples string `json:"examples"`
				}
				if err := json.Unmarshal([]byte(jsonOut), &got); err != nil {
					t.Fatal(err)
				}
				for what, text := range map[string]string{"text": stdout, "guidance": got.Guidance, "examples": got.Examples} {
					if what != "guidance" && !strings.Contains(text, "  "+tc.root+" ") {
						t.Errorf("%v %s lacks an example run as %q:\n%s", args, what, tc.root, text)
					}
					// Every run of the command is a run of the resolved name.
					if wrong := wrongRuns(tc.root, text); wrong != 0 {
						t.Errorf("%v %s runs the command %d times by a name other than %q:\n%s", args, what, wrong, tc.root, text)
					}
				}
				if args[1] != "agent-help" && !strings.Contains(got.Guidance, "`"+tc.root+" ") {
					t.Errorf("%v guidance = %q, want it to run %q", args, got.Guidance, tc.root)
				}
			}
		})
	}
}

func TestAgentHelpShowsMessagesDownloadAsTaskDrivenWithItsGuidance(t *testing.T) {
	top, _, err := run(t, nil, "", "agent-help")
	if err != nil {
		t.Fatalf("agent-help: %v", err)
	}
	if want := "  messages  Read the Messages of a Contact or a Ticket\n            read-only except: download\n"; !strings.Contains(top, want) {
		t.Errorf("agent-help lacks %q:\n%s", want, top)
	}
	got, _, err := run(t, nil, "", "agent-help", "messages", "download")
	if err != nil {
		t.Fatalf("agent-help messages download: %v", err)
	}
	for _, want := range []string{"Audience: task-driven\n", "signed and expires: download it promptly", "--clobber"} {
		if !strings.Contains(got, want) {
			t.Errorf("agent-help messages download lacks %q:\n%s", want, got)
		}
	}
	help, _, err := run(t, nil, "", "messages", "download", "--help")
	if err != nil {
		t.Fatalf("messages download --help: %v", err)
	}
	if strings.Contains(help, "signed and expires") {
		t.Errorf("--help shows agent-only guidance:\n%s", help)
	}
}
