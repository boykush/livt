package builder

import (
	"regexp"
	"slices"
	"strings"
	"testing"

	"github.com/boykush/livt/internal/diff"
	"github.com/boykush/livt/internal/i18n"
	"github.com/boykush/livt/internal/uri"
)

func prose(op diff.Op, value string, parts ...diff.Part) diff.Line {
	return diff.Line{Op: op, Field: diff.Field{Value: value, Prose: true}, Parts: parts}
}

func TestDiffProse(t *testing.T) {
	ctx := func(v string) diff.Line { return prose(diff.OpContext, v) }
	tests := []struct {
		name    string
		lines   []diff.Line
		want    []string
		notWant []string
	}{
		{
			name:  "markdown renders as html",
			lines: []diff.Line{ctx("## 背景"), ctx(""), ctx("- **強調**")},
			want:  []string{"<h2>背景</h2>", "<li><strong>強調</strong></li>"},
		},
		{
			name:    "only the changed line of a paragraph is marked",
			lines:   []diff.Line{ctx("一行目"), prose(diff.OpAdd, "二行目")},
			want:    []string{"一行目<br>", `<span class="diff-add">二行目</span>`},
			notWant: []string{`<p class="`},
		},
		{
			name: "a reworded line marks only the words that moved",
			lines: []diff.Line{prose(diff.OpDel, "目的の成果",
				diff.Part{Text: "目的の"}, diff.Part{Changed: true, Text: "成果"})},
			want: []string{`<span class="diff-del reworded">目的の<span class="moved">成果</span></span>`},
		},
		{
			name:  "a list item keeps its marker when its text changes",
			lines: []diff.Line{ctx("1. 一つ目"), prose(diff.OpAdd, "2. 二つ目")},
			want:  []string{`<li><span class="diff-add">二つ目</span></li>`},
		},
		{
			name:  "a code span is marked whole",
			lines: []diff.Line{prose(diff.OpAdd, "`livt://` で引ける")},
			want:  []string{`<span class="diff-add"><code>livt://</code></span>`},
		},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := string((&Builder{}).diffProse(tt.lines, "", true))
			for _, w := range tt.want {
				if !strings.Contains(got, w) {
					t.Errorf("got %q, want it to contain %q", got, w)
				}
			}
			for _, w := range tt.notWant {
				if strings.Contains(got, w) {
					t.Errorf("got %q, want it not to contain %q", got, w)
				}
			}
		})
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-11
func TestDiffProseOmitsWhatDidNotChange(t *testing.T) {
	ctx := func(v string) diff.Line { return prose(diff.OpContext, v) }
	add := func(v string) diff.Line { return prose(diff.OpAdd, v) }
	b := &Builder{Lang: i18n.Lang("ja")}
	tests := []struct {
		name  string
		lines []diff.Line
		want  string
	}{
		{
			// livt:automates livt://mapping/review-diff-between-revisions/rule/R-11/example/EX-01
			// livt:automates livt://mapping/review-diff-between-revisions/rule/R-11/example/EX-02
			name:  "one unchanged line of a paragraph",
			lines: []diff.Line{ctx("一行目"), add("二行目"), ctx("三行目"), ctx("四行目")},
			want: `[1]<p>一行目</p>[/]<p><span class="diff-add">二行目</span></p>` +
				`[2]<p>三行目<br>四行目</p>[/]`,
		},
		{
			name:  "a heading and a paragraph beside the change, blank lines not counted",
			lines: []diff.Line{ctx("## 背景"), ctx(""), ctx("段落"), ctx(""), add("変わった段落")},
			want:  `[2]<h2>背景</h2><p>段落</p>[/]<p><span class="diff-add">変わった段落</span></p>`,
		},
		{
			name:  "the items of a list, which keeps its numbers",
			lines: []diff.Line{ctx("1. 一"), ctx("2. 二"), add("3. 三"), ctx("4. 四")},
			want: `[2]<ol><li>一</li><li>二</li></ol>[/]<ol start="3"><li><span class="diff-add">三</span></li></ol>` +
				`[1]<ol start="4"><li>四</li></ol>[/]`,
		},
		{
			name:  "a paragraph stays whole when a break falls inside its mark-up",
			lines: []diff.Line{ctx("**強く"), ctx("言う**"), add("二行目")},
			want:  `<p><strong>強く<br>言う</strong><br><span class="diff-add">二行目</span></p>`,
		},
		{
			name:  "a code block with a change in it stays whole",
			lines: []diff.Line{ctx("前"), ctx(""), ctx("```"), ctx("a"), add("b"), ctx("```"), ctx(""), ctx("後")},
			want:  "[1]<p>前</p>[/]<pre><code>ab</code></pre>[1]<p>後</p>[/]",
		},
		{
			name:  "a body with no change",
			lines: []diff.Line{ctx("一行目"), ctx("二行目")},
			want:  `[2]<p>一行目<br>二行目</p>[/]`,
		},
	}
	fold := regexp.MustCompile(`<details class="diff-fold"><summary>変更のない(\d+)行</summary>`)
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			got := fold.ReplaceAllString(string(b.diffProse(tt.lines, "", false)), "[$1]")
			got = strings.ReplaceAll(strings.ReplaceAll(got, "</details>", "[/]"), "\n", "")
			if got != tt.want {
				t.Errorf("got  %s\nwant %s", got, tt.want)
			}
		})
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-11/example/EX-03
func TestDiffShowsTheWholeBodyOfWhatCameOrWent(t *testing.T) {
	for _, became := range []diff.Became{diff.BecameAdded, diff.BecameWithdrawn} {
		op := diff.OpAdd
		if became == diff.BecameWithdrawn {
			op = diff.OpDel
		}
		c := diff.Change{URI: uri.Story("pay"), Kind: uri.KindStory, Became: became,
			Lines: []diff.Line{prose(op, "一行目"), prose(op, "二行目")}}
		before, after := (&Builder{}).diffCards(c, uri.KindStory)
		for _, l := range slices.Concat(before.Lines, after.Lines) {
			if strings.Contains(string(l.HTML), "<details") || !strings.Contains(string(l.HTML), "二行目") {
				t.Errorf("%s: got %q, want the body read whole", became, l.HTML)
			}
		}
		if len(before.Lines)+len(after.Lines) == 0 {
			t.Errorf("%s: no body drawn", became)
		}
	}
}
