package builder

import (
	"os"
	"path/filepath"

	"github.com/boykush/livt/internal/domain"
	"github.com/boykush/livt/internal/uri"
)

func (b *Builder) hasStoryPage(storyKey domain.StoryKey) bool {
	path := filepath.Join(b.StoriesDir, storyKey.Value+".md")
	_, err := os.Stat(path)
	return err == nil
}

func (b *Builder) hasExampleMapping(storyKey domain.StoryKey) bool {
	path := filepath.Join(b.MappingsDir, storyKey.Value+".yaml")
	_, err := os.Stat(path)
	return err == nil
}

func (b *Builder) buildStory(path string, story *domain.Story, mappingPath string, opportunities []opportunityRef, storyCards []storyMapRef, mapping *mappingView) error {
	f, err := os.Create(path)
	if err != nil {
		return err
	}
	defer f.Close()
	return renderStory(f, b.Lang, story, b.markdown(story.Body, b.StoriesDir, "../"), mappingPath, opportunities, storyCards, mapping, b.diffMark("../", uri.Story(story.Key.Value)))
}
