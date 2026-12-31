package diff

import (
	"path/filepath"
	"reflect"
	"testing"
)

func TestAlignSetsWhatIsOneThingLevel(t *testing.T) {
	step := func(key, value string) Field { return labelled(LabelStep, value).keyed(key) }
	tests := []struct {
		name          string
		before, after []Field
		want          []Pair
	}{
		{"what both hold is level past an addition", []Field{step("", "a"), step("", "b")}, []Field{step("", "a"), step("", "new"), step("", "b")}, []Pair{{0, 0}, {-1, 1}, {1, 2}}},
		{"a reworded one is level", []Field{step("", "電話でキャンセルを頼む")}, []Field{step("", "画面でキャンセルを頼む")}, []Pair{{0, 0}}},
		{"one that grew is level", []Field{step("", "キャンセルの電話がつながらない")}, []Field{step("", "キャンセルの電話がつながらない\n窓口が開いているのは平日の昼だけで、注文の多い夜や休日には誰も出ない")}, []Pair{{0, 0}}},
		{"its key holds on to one reworded past recognition", []Field{step("k", "ABC")}, []Field{step("", "xyz"), step("k", "DEF")}, []Pair{{-1, 0}, {0, 1}}},
		{"what has nothing in common is not set level", []Field{step("", "ABC")}, []Field{step("", "xyz")}, []Pair{{0, -1}, {-1, 0}}},
		{"another label is another thing", []Field{labelled(LabelActivity, "a")}, []Field{step("", "a")}, []Pair{{0, -1}, {-1, 0}}},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			if got := Align(tt.before, tt.after); !reflect.DeepEqual(got, tt.want) {
				t.Errorf("got %v, want %v", got, tt.want)
			}
		})
	}
}

// Giving a story its card adds its key to the map, and the map says what it said.
func TestCompareLeavesOutAKeyGivenToACard(t *testing.T) {
	scan := func(card string) *Snapshot {
		dirs := repoDirs(t.TempDir())
		write(t, filepath.Join(dirs.USM, "shop.yaml"), "activities:\n  - name: 買う\n    steps:\n      - name: 選ぶ\n        stories:\n          - name: 比べる\n"+card)
		s, err := Scan(dirs)
		if err != nil {
			t.Fatal(err)
		}
		return s
	}
	if changes := Compare(scan(""), scan("            key: compare-items\n")); len(changes) != 0 {
		t.Errorf("a key alone reads as a change: %+v", changes)
	}
}
