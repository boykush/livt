package builder

import (
	"strings"
	"testing"

	"github.com/boykush/livt/internal/diff"
	"github.com/boykush/livt/internal/domain"
	"github.com/boykush/livt/internal/uri"
)

func rowTexts(block diffBlockView) []string {
	text := func(n *diffNoteView) string {
		if n == nil {
			return "-"
		}
		return n.Op + n.Text
	}
	var rows []string
	for _, r := range block.Rows {
		rows = append(rows, text(r.Before)+" | "+text(r.After))
	}
	return rows
}

func wantRows(t *testing.T, block diffBlockView, want ...string) {
	t.Helper()
	if got := rowTexts(block); strings.Join(got, "\n") != strings.Join(want, "\n") {
		t.Errorf("got rows\n%s\nwant\n%s", strings.Join(got, "\n"), strings.Join(want, "\n"))
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-08/example/EX-08
func TestACanvasIsComparedBoxByBox(t *testing.T) {
	b := Builder{Lang: "ja"}
	sheet := b.diffSheet(sampleCanvasDiff())

	if len(sheet.Blocks) != 4 {
		t.Fatalf("got %d blocks, want one for each box that holds something", len(sheet.Blocks))
	}
	ideas, problems, metrics := sheet.Blocks[0], sheet.Blocks[1], sheet.Blocks[3]
	if ideas.Changed || !problems.Changed || !metrics.Changed {
		t.Error("the boxes that changed are not the ones set apart")
	}
	if problems.Heading != "課題" || problems.Number != "2" {
		t.Errorf("a box is headed %q %q", problems.Number, problems.Heading)
	}
	wantRows(t, problems,
		"-キャンセルの電話がつながらない | +発送の直前だと、キャンセルの電話がつながらない",
		"- | +届け先の書き間違いに、あとから気づく")
	wantRows(t, metrics, "-電話の件数 | -")

	page := renderedDiff(t, &diff.Result{Changes: []diff.Change{sampleCanvasDiff()}})
	if !strings.Contains(page, `<span class="moved">発送の直前だと、</span>`) {
		t.Error("the words that changed are not marked inside the sticky")
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-08/example/EX-09
func TestAStoryMapIsComparedActivityByActivity(t *testing.T) {
	b := Builder{Lang: "ja"}
	sheet := b.diffSheet(sampleStoryMapDiff())

	if len(sheet.Blocks) != 2 {
		t.Fatalf("got %d blocks, want one for each activity", len(sheet.Blocks))
	}
	wantRows(t, sheet.Blocks[0],
		" 注文を見直す |  注文を見直す",
		" 注文の履歴を開く |  注文の履歴を開く",
		"- | +届け先を確かめる")
	wantRows(t, sheet.Blocks[1],
		" 注文を取り消す |  注文を取り消す",
		"-電話でキャンセルを頼む | +画面でキャンセルを頼む",
		" 注文をキャンセルする |  注文をキャンセルする")
}

func TestAUserTaskMovedToAnotherActivityLeavesOneAndJoinsTheOther(t *testing.T) {
	line := func(op diff.Op, label, value string) diff.Line {
		return diff.Line{Op: op, Field: diff.Field{Label: label, Value: value}}
	}
	b := Builder{Lang: "ja"}
	sheet := b.diffSheet(diff.Change{Kind: uri.KindStoryMap, URI: uri.StoryMap("shop"), Became: diff.BecameChanged, Lines: []diff.Line{
		line(diff.OpContext, diff.LabelActivity, "A"),
		line(diff.OpDel, diff.LabelStep, "動く"),
		line(diff.OpContext, diff.LabelActivity, "B"),
		line(diff.OpAdd, diff.LabelStep, "動く"),
	}})
	wantRows(t, sheet.Blocks[0], " A |  A", "-動く | -")
	wantRows(t, sheet.Blocks[1], " B |  B", "- | +動く")
}

func TestASheetOffersTheCommentOfItsPullRequest(t *testing.T) {
	c := sampleCanvasDiff()
	c.Path, c.Line = "discoveries/opportunity-canvases/after-the-order.yaml", 4
	page := renderedReview(t, "https://github.com/acme/shop/pull/7", &diff.Result{Changes: []diff.Change{c}})
	if !strings.Contains(page, "https://github.com/acme/shop/pull/7/files#"+fileAnchor(c.Path)+"R4") {
		t.Error("a changed canvas does not lead to its line in the pull request")
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-08/example/EX-10
func TestAProvisionalRuleIsPalerThanAnAgreedOne(t *testing.T) {
	const pale, agreed = "bg-sticky-provisional-rule", "bg-sticky-rule"
	b := Builder{Lang: "ja"}
	before, after := b.diffCards(sampleAgreementDiff(), uri.KindRule)
	if !strings.Contains(before.Tone, pale) || !strings.Contains(after.Tone, agreed) {
		t.Errorf("agreeing a rule goes from %q to %q", before.Tone, after.Tone)
	}

	dropped := sampleAgreementDiff()
	dropped.Became = diff.BecameWithdrawn
	if _, after := b.diffCards(dropped, uri.KindRule); !strings.Contains(after.Tone, pale) {
		t.Errorf("a provisional rule that was dropped is %q", after.Tone)
	}

	standing := diff.Entry{Fields: []diff.Field{{Value: "ルール"}, diff.StatusField(domain.RuleProposed)}}
	if item := b.diffContextItem(uri.Rule("shop", "R-01"), standing); !strings.Contains(item.After[0].Tone, pale) {
		t.Errorf("a provisional rule that stood still is %q", item.After[0].Tone)
	}
}

// livt:automates livt://mapping/review-diff-between-revisions/rule/R-06/example/EX-02
func TestAStatusThatChangedReadsInTheSitesWords(t *testing.T) {
	b := Builder{Lang: "ja"}
	c := sampleAgreementDiff()
	del, add := diff.Reworded(diff.StatusField(domain.RuleProposed), diff.StatusField(domain.RuleAccepted))
	c.Lines = append(c.Lines[:1], del, add)
	before, after := b.diffCards(c, uri.KindRule)
	for _, tt := range []struct {
		card diffCardView
		want string
	}{{before, "状態: 提案された"}, {after, "状態: 合意された"}} {
		if l := tt.card.Lines[1]; l.Text != tt.want || l.Parts != nil {
			t.Errorf("a changed status reads %q %v, want %q", l.Text, l.Parts, tt.want)
		}
	}
}
