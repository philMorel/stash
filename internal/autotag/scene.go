package autotag

import (
	"context"
	"slices"
	"time"

	"github.com/stashapp/stash/pkg/match"
	"github.com/stashapp/stash/pkg/models"
	"github.com/stashapp/stash/pkg/scene"
)

type SceneFinderUpdater interface {
	models.SceneQueryer
	models.SceneUpdater
	models.StudioIDLoader
	models.LockedFieldLoader
}

type ScenePerformerUpdater interface {
	models.PerformerIDLoader
	models.LockedFieldLoader
	models.SceneUpdater
}

type SceneTagUpdater interface {
	models.TagIDLoader
	models.LockedFieldLoader
	models.SceneUpdater
}

func getSceneFileTagger(s *models.Scene, cache *match.Cache) tagger {
	return tagger{
		ID:      s.ID,
		Type:    "scene",
		Name:    s.DisplayName(),
		Path:    s.Path,
		trimExt: true, // trim extension for scene files
		cache:   cache,
	}
}

// ScenePerformers tags the provided scene with performers whose name matches the scene's path.
//
// Scenes will not be tagged if performers are locked.
func ScenePerformers(ctx context.Context, s *models.Scene, rw ScenePerformerUpdater, performerReader models.PerformerAutoTagQueryer, cache *match.Cache) error {
	locked, err := s.LoadIsLocked(ctx, rw, models.SceneLockableFieldPerformers)
	if err != nil {
		return err
	}
	if locked {
		return nil
	}

	t := getSceneFileTagger(s, cache)

	return t.tagPerformers(ctx, performerReader, func(subjectID, otherID int) (bool, error) {
		if err := s.LoadPerformerIDs(ctx, rw); err != nil {
			return false, err
		}
		existing := s.PerformerIDs.List()

		if slices.Contains(existing, otherID) {
			return false, nil
		}

		if err := scene.AddPerformer(ctx, rw, s, otherID); err != nil {
			return false, err
		}

		return true, nil
	})
}

// SceneStudios tags the provided scene with studios whose names match the scene's path.
//
// Scenes will not be tagged if studio is locked.
func SceneStudios(ctx context.Context, s *models.Scene, rw SceneFinderUpdater, studioReader models.StudioAutoTagQueryer, cache *match.Cache) error {
	locked, err := s.LoadIsLocked(ctx, rw, models.SceneLockableFieldStudio)
	if err != nil {
		return err
	}
	if locked {
		return nil
	}
	t := getSceneFileTagger(s, cache)

	return t.tagStudios(ctx, studioReader, func(subjectID, otherID int) (bool, error) {
		if err := s.LoadStudioIDs(ctx, rw); err != nil {
			return false, err
		}
		existing := s.StudioIDs.List()

		if slices.Contains(existing, otherID) {
			return false, nil
		}

		if err := scene.AddStudio(ctx, rw, s, otherID); err != nil {
			return false, err
		}

		return true, nil
	})
}

// SceneTags tags the provided scene with tags whose name matches the scene's path.
//
// Scenes will not be tagged if tags are locked.
func SceneTags(ctx context.Context, s *models.Scene, rw SceneTagUpdater, tagReader models.TagAutoTagQueryer, cache *match.Cache) error {
	locked, err := s.LoadIsLocked(ctx, rw, models.SceneLockableFieldTags)
	if err != nil {
		return err
	}
	if locked {
		return nil
	}

	t := getSceneFileTagger(s, cache)

	return t.tagTags(ctx, tagReader, func(subjectID, otherID int) (bool, error) {
		if err := s.LoadTagIDs(ctx, rw); err != nil {
			return false, err
		}
		existing := s.TagIDs.List()

		if slices.Contains(existing, otherID) {
			return false, nil
		}

		if err := scene.AddTag(ctx, rw, s, otherID); err != nil {
			return false, err
		}

		return true, nil
	})
}

// SceneDate extracts a date from the scene path and sets it to scene.Date if not already set.
func SceneDate(ctx context.Context, s *models.Scene, rw models.SceneUpdater) error {
	t := getSceneFileTagger(s, nil)
	return t.tagDates(ctx, func(dateStr string) (bool, error) {
		if s.Date != nil {
			return false, nil
		}
		tm, err := time.Parse("2006-01-02", dateStr)
		if err != nil {
			return false, err
		}
		dateModel := models.Date{Time: tm}
		partial := models.NewScenePartial()
		partial.Date = models.NewOptionalDate(dateModel)
		_, err = rw.UpdatePartial(ctx, s.ID, partial)
		return err == nil, err
	})
}
