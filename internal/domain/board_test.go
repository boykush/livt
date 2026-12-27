package domain

import (
	"slices"
	"testing"
)

func boardMap(key string, stories ...string) *StoryMap {
	step := Step{Key: "step", Name: "Step"}
	for _, s := range stories {
		step.Stories = append(step.Stories, StoryCard{Key: StoryKey{Value: s}, Name: s})
	}
	return &StoryMap{OpportunityKey: OpportunityKey{Value: key}, Activities: []Activity{{Key: "a", Name: "A", Steps: []Step{step}}}}
}

func storyKeys(values ...string) []StoryKey {
	keys := make([]StoryKey, len(values))
	for i, v := range values {
		keys[i] = StoryKey{Value: v}
	}
	return keys
}

// livt:automates livt://mapping/see-canvas-to-mappings-on-one-board/rule/R-03/example/EX-02
// livt:automates livt://mapping/see-canvas-to-mappings-on-one-board/rule/R-03/example/EX-03
func TestMapsWithNoOpportunityShareABoardWithTheirMappingsNear(t *testing.T) {
	maps := []*StoryMap{boardMap("map-a", "z"), boardMap("map-b", "m")}
	boards := DeriveBoards(nil, nil, maps, storyKeys("a-loose", "m", "z"), nil, NewOpportunityOrder(nil))
	if len(boards) != 1 || boards[0].Opportunity != nil || len(boards[0].Groups) != 2 {
		t.Fatalf("boards = %+v, want the shared one with a group per map", boards)
	}
	for i, want := range []string{"z", "m"} {
		if g := boards[0].Groups[i]; g.Map != maps[i] || !slices.Equal(g.Mappings, storyKeys(want)) {
			t.Errorf("group %d = %+v, want its map and %s", i, g, want)
		}
	}
	if got := boards[0].Mappings(); !slices.Equal(got, storyKeys("z", "m", "a-loose")) {
		t.Errorf("mappings lie as %v, want the loose one last", got)
	}
}

// livt:automates livt://mapping/see-canvas-to-mappings-on-one-board/rule/R-03/example/EX-04
func TestPuttingAStoryOnAMapMovesItsMappingToThatBoard(t *testing.T) {
	opportunities := []*Opportunity{{Key: OpportunityKey{Value: "demo"}, Name: "Demo"}}
	order := NewOpportunityOrder(opportunities)
	held := storyKeys("kept", "moving")

	before := DeriveBoards(opportunities, nil, []*StoryMap{boardMap("demo", "kept")}, held, nil, order)
	if len(before) != 2 || !slices.Equal(before[1].Loose, storyKeys("moving")) {
		t.Fatalf("before: %+v, want the mapping on the shared board", before)
	}
	after := DeriveBoards(opportunities, nil, []*StoryMap{boardMap("demo", "kept", "moving")}, held, nil, order)
	if len(after) != 1 || !slices.Equal(after[0].Mappings(), held) {
		t.Fatalf("after: %+v, want both on the opportunity's board and no shared one", after)
	}
}
