package cmd

import (
	"cmp"
	"encoding/json"
	"fmt"
	"io"
	"io/fs"
	"regexp"
	"strings"

	"github.com/boykush/livt/internal/codification"
	"github.com/boykush/livt/internal/collect"
	"github.com/boykush/livt/internal/parser"
	"github.com/boykush/livt/internal/uri"
	"github.com/caarlos0/env/v11"
	"github.com/spf13/cobra"
)

// newGlossaryCmd is a help topic, read as `livt help glossary` the way Git's is.
// It is hidden because cobra would list it as `livt glossary`, which reads as
// the glossary of the reader's own product.
func newGlossaryCmd(own fs.FS) *cobra.Command {
	topic := &cobra.Command{
		Use:    "glossary",
		Short:  "What livt's own words mean",
		Hidden: true,
	}
	topic.SetHelpFunc(func(cmd *cobra.Command, _ []string) {
		if err := writeGlossary(cmd.OutOrStdout(), own, glossaryDir()); err != nil {
			cmd.PrintErrln("Error:", err)
		}
	})
	return topic
}

// glossaryDir is where the terms are read from: Japanese for a Japanese locale,
// and English for any other, which is livt's own default.
func glossaryDir() string {
	// String fields have no conversion to fail, so ParseAs cannot return an error.
	cfg, _ := env.ParseAs[environment]()
	if strings.HasPrefix(cmp.Or(cfg.LCAll, cfg.LCMessages, cfg.Lang), "ja") {
		return "ubiquitous"
	}
	return "internal/glossary/en"
}

// livtLink is a link to a livt URI. In livt's own definitions it is an address
// in livt's repository; to a reader it would name a term of their own product,
// so only the words of the link are shown.
var livtLink = regexp.MustCompile(`\[([^\]]*)\]\(livt://[^)\s]*\)`)

func writeGlossary(out io.Writer, own fs.FS, dir string) error {
	glossary, err := fs.Sub(own, dir)
	if err != nil {
		return err
	}
	terms, err := parser.ParseAllTermsFS(glossary)
	if err != nil {
		return err
	}
	rules, err := ownDomainRules(own)
	if err != nil {
		return err
	}

	var b strings.Builder
	fmt.Fprintf(&b, `What livt's own words mean, in livt %s.

A list under a word holds livt's domain rules about it. The words of your own
product are not here: they are in the ubiquitous/ of its livt repository.
`, livtVersion())
	for _, term := range terms {
		// The key stands beside the name because it is the word livt's English
		// text and its skills use.
		fmt.Fprintf(&b, "\n## %s (%s)\n\n%s\n", term.Name, uri.TermRef(term.Ctx, term.Key), term.Definition)
		if term.Explanation != "" {
			fmt.Fprintf(&b, "\n%s\n", term.Explanation)
		}
		for i, rule := range rules.For(uri.Term(term.Ctx, term.Key)) {
			if i == 0 {
				b.WriteString("\n")
			}
			fmt.Fprintf(&b, "- %s\n", strings.Join(rule.Names, " / "))
		}
	}
	_, err = io.WriteString(out, livtLink.ReplaceAllString(b.String(), "$1"))
	return err
}

// ownDomainRules reads the rules from the report livt collected of itself: the
// marks are in the source, which a binary does not carry.
func ownDomainRules(own fs.FS) (*codification.Index, error) {
	const path = "automations/boykush/livt.json"
	data, err := fs.ReadFile(own, path)
	if err != nil {
		return nil, err
	}
	var report collect.Report
	if err := json.Unmarshal(data, &report); err != nil {
		return nil, fmt.Errorf("parse %s: %w", path, err)
	}
	return codification.NewIndex([]codification.Reported{{Repo: report.Repo, Rev: report.Rev, Marks: report.DomainRules}}), nil
}
