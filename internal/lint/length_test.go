package lint

import (
	"strings"
	"testing"
)

// livt:automates livt://mapping/warn-about-long-term-definitions/rule/R-02
func TestLengthCountsProseOnly(t *testing.T) {
	// livt:automates livt://mapping/warn-about-long-term-definitions/rule/R-02/example/EX-01
	t.Run("code blocks and images are left out", func(t *testing.T) {
		diagram := "```mermaid\ngraph TD\n" + strings.Repeat("  注文 --> 出荷\n", 100) + "```"
		body := "注文の流れ。\n\n" + diagram + "\n\n![とても長い図の説明](flow.png)\n\n    字下げのコード\n"
		if got := length(body); got != 6 {
			t.Errorf("length = %d, want 6: only the sentence", got)
		}
	})
	// livt:automates livt://mapping/warn-about-long-term-definitions/rule/R-02/example/EX-02
	t.Run("a link counts by its text", func(t *testing.T) {
		if got := length("[発見](livt://ubiquitous/bdd/discovery)で探る。\nhttps://example.com/a/long/address"); got != 6 {
			t.Errorf("length = %d, want 6: the address is not prose", got)
		}
	})
	t.Run("emphasis, lists and inline code are prose", func(t *testing.T) {
		if got := length("**注文**は\n\n- `出荷`の前\n"); got != 7 {
			t.Errorf("length = %d, want 7", got)
		}
	})
}

// livt:automates livt://mapping/warn-about-long-term-definitions/rule/R-03
func TestLengthCountsAHalfWidthCharacterAsHalf(t *testing.T) {
	// livt:automates livt://mapping/warn-about-long-term-definitions/rule/R-03/example/EX-01
	t.Run("Japanese and twice as much English are as long", func(t *testing.T) {
		ja, en := length(strings.Repeat("字", 250)), length(strings.Repeat("a", 500))
		if ja != 250 || en != 250 {
			t.Errorf("lengths = %d and %d, want 250 for both", ja, en)
		}
	})
	// livt:automates livt://mapping/warn-about-long-term-definitions/rule/R-03/example/EX-02
	t.Run("mixed text adds the two up", func(t *testing.T) {
		if got := length("livtに残す"); got != 5 {
			t.Errorf("length = %d, want 5", got)
		}
	})
	t.Run("half a character left over is rounded up", func(t *testing.T) {
		if got := length("字a"); got != 2 {
			t.Errorf("length = %d, want 2", got)
		}
	})
	t.Run("half-width katakana is half, Japanese punctuation is not", func(t *testing.T) {
		if got := length("ｱｲ「…」、。"); got != 6 {
			t.Errorf("length = %d, want 6", got)
		}
	})
}
