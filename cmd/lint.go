package cmd

import (
	"fmt"
	"io"
	"path/filepath"

	"github.com/boykush/livt/internal/config"
	"github.com/boykush/livt/internal/lint"
	"github.com/spf13/cobra"
)

var lintRoot string

func init() {
	lintCmd.Flags().StringVar(&lintRoot, "root", ".", "the livt repository to check")
	rootCmd.AddCommand(lintCmd)
}

var lintCmd = &cobra.Command{
	Use:   "lint",
	Short: "Warn about what is getting hard to maintain",
	Long: fmt.Sprintf(`Warn about what livt can read but a team will find hard to maintain.

livt build stops at a file it cannot read. This command looks at files that
read well, and a warning is a prompt to look again, not a verdict: warnings
leave the exit status at zero.

It checks one thing: a term whose definition in ubiquitous/ is long. Only the
prose is counted. Code blocks, which is where a diagram is written, images,
and the addresses of links are not. The length is in full-width characters,
and a half-width character is half of one, so %[1]d is %[1]d characters of
Japanese or %[2]d of English.

The limit is %[1]d unless livt.yaml sets another:

    lint:
      definition_length: 150`, config.DefaultDefinitionLength, config.DefaultDefinitionLength*2),
	Args: cobra.NoArgs,
	RunE: func(cmd *cobra.Command, args []string) error {
		cmd.SilenceUsage = true
		return lintRepository(cmd.OutOrStdout(), lintRoot)
	},
}

// longDefinitionAdvice is printed once under the terms it is about. A length
// cannot tell which of the two reasons made a definition long, so it asks.
const longDefinitionAdvice = `
For each, ask why it is long:
  - Does it explain behaviour? Move that to the domain code as a domain rule,
    or to the example mapping of the story that decided it.
  - Does it explain what another term already explains? Leave it to that term's
    definition, and link to it.`

func lintRepository(out io.Writer, root string) error {
	cfg, err := config.Load(filepath.Join(root, config.Path))
	if err != nil {
		return err
	}
	const ubiquitousDir = "ubiquitous"
	checked, long, err := lint.Definitions(filepath.Join(root, ubiquitousDir), cfg.DefinitionLength)
	if err != nil {
		return err
	}
	if len(long) == 0 {
		fmt.Fprintf(out, "ok: %d definition(s) checked, none longer than %d\n", checked, cfg.DefinitionLength)
	} else {
		for _, d := range long {
			fmt.Fprintf(out, "warning: %s: the definition of %s is %d characters long, over %d\n",
				filepath.ToSlash(filepath.Join(ubiquitousDir, d.Path)), d.Name, d.Length, cfg.DefinitionLength)
		}
		fmt.Fprintln(out, longDefinitionAdvice)
	}
	return lintDesignRules(out, root)
}

// lintDesignRules reports the design rule files livt reads past or reads
// short. A repository that writes no design rule hears nothing about them.
func lintDesignRules(out io.Writer, root string) error {
	const designRulesDir = "design-rules"
	checked, issues, err := lint.DesignRules(filepath.Join(root, designRulesDir))
	if err != nil {
		return err
	}
	for _, i := range issues {
		path := filepath.ToSlash(filepath.Join(designRulesDir, i.Path))
		switch {
		case i.NoInterface:
			fmt.Fprintf(out, "warning: %s: not read as a design rule, because it is under no interface; move it to %s/{interface}/\n", path, designRulesDir)
		case i.NoName:
			fmt.Fprintf(out, "warning: %s: the design rule has no name; write the rule itself as name in the frontmatter\n", path)
		}
	}
	mappingsDir := filepath.Join("discoveries", "example-mappings")
	missing, err := lint.DesignRuleRefs(filepath.Join(root, mappingsDir), filepath.Join(root, designRulesDir))
	if err != nil {
		return err
	}
	for _, m := range missing {
		if m.RuleID == "" {
			fmt.Fprintf(out, "warning: %s: design_rules lists %s, which is not written; add %s/%s.md or correct the reference\n",
				filepath.ToSlash(filepath.Join(mappingsDir, m.Mapping)), m.Ref, designRulesDir, m.Ref)
			continue
		}
		fmt.Fprintf(out, "warning: %s: rule %s stands in for the design rule %s, which is not written; add %s/%s.md or correct the reference\n",
			filepath.ToSlash(filepath.Join(mappingsDir, m.Mapping)), m.RuleID, m.Ref, designRulesDir, m.Ref)
	}
	if len(issues) == 0 && len(missing) == 0 && checked > 0 {
		fmt.Fprintf(out, "ok: %d design rule(s) checked\n", checked)
	}
	return nil
}
