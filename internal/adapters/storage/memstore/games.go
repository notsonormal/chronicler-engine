package memstore

import (
	"context"
	"fmt"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/story"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func (s *memStore) InitialGame(context.Context) (ident.GameID, bool, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.games.InitialGame()
}

func (s *memStore) SetInitialGame(_ context.Context, id ident.GameID) error {
	return s.write(func() (bool, error) {
		if err := s.games.SetInitialGame(id); err != nil {
			return false, err
		}
		return true, nil
	})
}

func (s *memStore) Game(_ context.Context, id ident.GameID) (story.Game, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.games.Game(id)
}

func (s *memStore) ListSavedGames(_ context.Context, exclude *ident.GameID, page, pageSize int) (story.GamePage, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.games.ListSavedGames(exclude, page, pageSize)
}

func (s *memStore) ListAllGameIDs(context.Context) ([]ident.GameID, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.games.ListAllGameIDs(), nil
}

func (s *memStore) GamesPerWorld(context.Context) (map[ident.WorldKey]int, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	counts := map[ident.WorldKey]int{}
	for _, g := range s.games.Games {
		counts[g.Game.WorldKey]++
	}
	return counts, nil
}

func (s *memStore) CreateGame(_ context.Context, ng story.NewGame) (ident.GameID, error) {
	if strings.TrimSpace(ng.Name) == "" || strings.TrimSpace(ng.DisplayName) == "" {
		return 0, bad("game name and display name must not be empty")
	}
	normSettings, err := ng.Settings.NormalizeAndCheck()
	if err != nil {
		return 0, bad("%s", err)
	}
	var id ident.GameID
	err = s.writeStory(func() (bool, error) {
		w, err := s.worldLocked(ng.WorldKey)
		if err != nil {
			return false, err
		}
		per, err := s.personaLocked(ng.PersonaKey)
		if err != nil {
			return false, err
		}
		if !per.FitsWorld(ng.WorldKey) {
			return false, fmt.Errorf("%w: persona %q, world %q", ports.ErrPersonaMismatch, ng.PersonaKey, ng.WorldKey)
		}
		if err := normSettings.Presets.Check(normSettings.NarratorMode, s.presetLookup(nil)); err != nil {
			return false, err
		}
		g := story.Game{
			WorldKey: ng.WorldKey, PersonaKey: ng.PersonaKey, Name: ng.Name,
			DisplayName: strings.TrimSpace(ng.DisplayName), Settings: normSettings,
		}
		w.Characters = s.charactersLocked(ng.WorldKey)
		var addedBytes int64
		id, addedBytes, err = s.games.StartGame(g, w, per, func(n int64) error { return s.checkLimitLocked(n) })
		if err != nil {
			return false, err
		}
		s.gamesBytes += addedBytes
		return true, nil
	})
	if err != nil {
		return 0, err
	}
	return id, nil
}

func (s *memStore) ResetGame(_ context.Context, id ident.GameID, newName string) (ident.GameID, error) {
	if strings.TrimSpace(newName) == "" {
		return 0, bad("new game name must not be empty")
	}
	var nid ident.GameID
	err := s.writeStory(func() (bool, error) {
		old, err := s.games.GameRecord(id)
		if err != nil {
			return false, err
		}
		w, err := s.worldLocked(old.Game.WorldKey)
		if err != nil {
			return false, err
		}
		per, err := s.personaLocked(old.Game.PersonaKey)
		if err != nil {
			return false, err
		}
		if newName == old.Game.Name {
			return false, fmt.Errorf("%w: game name %q", errtext.ErrDuplicateName, newName)
		}
		g := story.Game{
			WorldKey: old.Game.WorldKey, PersonaKey: old.Game.PersonaKey, Name: newName,
			DisplayName: old.Game.DisplayName, Settings: old.Game.Settings,
		}
		w.Characters = s.charactersLocked(old.Game.WorldKey)
		oldBytes := old.bytes
		wasInitial := s.games.HasInitial && s.games.InitialGameID == id
		hasAnyInitial := s.games.HasInitial
		copied := make([]story.PlayerChange, 0, len(old.PlayerChanges))
		for _, p := range old.PlayerChanges {
			copied = append(copied, clonePlayerChange(p))
		}
		copiedBytes := playerChangesBytes(copied)
		nid, _, err = s.games.InsertGame(g, w, per, func(newBytes int64) error {
			return s.checkLimitLocked(newBytes + copiedBytes - oldBytes)
		})
		if err != nil {
			return false, err
		}
		if wasInitial || !hasAnyInitial {
			s.games.InitialGameID = nid
			s.games.HasInitial = true
		}
		newRec := s.games.Games[nid]
		for i := range copied {
			s.games.Seqs.PlayerCard++
			copied[i].ID = s.games.Seqs.PlayerCard
			copied[i].GameID = nid
		}
		newRec.PlayerChanges = copied
		newRec.bytes = gameRecBytes(newRec)
		s.gamesBytes += newRec.bytes - oldBytes
		for i := range s.llmMessages {
			if s.llmMessages[i].GameID != nil && *s.llmMessages[i].GameID == id {
				cp := nid
				s.llmMessages[i].GameID = &cp
			}
		}
		delete(s.games.Games, id)
		return true, nil
	})
	if err != nil {
		return 0, err
	}
	return nid, nil
}

func (s *memStore) DeleteGame(_ context.Context, id ident.GameID) error {
	return s.writeStory(func() (bool, error) {
		old := s.games.Games[id]
		deleted, err := s.games.DeleteGame(id)
		if err != nil || !deleted {
			return false, err
		}
		if old != nil {
			s.gamesBytes -= old.bytes
		}
		kept := s.llmMessages[:0]
		for _, m := range s.llmMessages {
			if m.GameID != nil && *m.GameID == id {
				continue
			}
			kept = append(kept, m)
		}
		clear(s.llmMessages[len(kept):])
		s.llmMessages = kept
		s.llmBytes = allLLMBytes(s.llmMessages)
		return true, nil
	})
}

func (s *memStore) Story(_ context.Context, id ident.GameID) ([]story.Message, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.games.Story(id)
}

func (s *memStore) StoryWindow(_ context.Context, id ident.GameID, query ports.StoryWindowQuery) (ports.StoryWindow, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.games.StoryWindow(id, query)
}

func (s *memStore) StoryOutline(_ context.Context, id ident.GameID) ([]story.OutlineRow, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.games.StoryOutline(id)
}

func (s *memStore) Dock(_ context.Context, id ident.GameID) (story.Dock, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.games.Dock(id)
}

func (s *memStore) RewriteChats(_ context.Context, id ident.GameID) (map[ident.MessageID]story.RewriteChat, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.games.RewriteChats(id)
}

func (s *memStore) MemoryEntries(_ context.Context, id ident.GameID) ([]story.MemoryEntry, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.games.MemoryEntries(id)
}

func (s *memStore) CardChanges(_ context.Context, id ident.GameID) ([]story.CardChange, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.games.CardChanges(id)
}

func (s *memStore) HistoryCuts(_ context.Context, id ident.GameID) ([]story.HistoryCutRecord, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.games.HistoryCuts(id)
}

func (s *memStore) PlayerChanges(_ context.Context, id ident.GameID) ([]story.PlayerChange, error) {
	s.mu.RLock()
	defer s.mu.RUnlock()
	return s.games.PlayerChanges(id)
}

func SetLegacyGamePresets(st ports.Store, id ident.GameID, mode world.NarratorMode, bundle settings.ModePresetBundle) error {
	var ms *memStore
	switch x := st.(type) {
	case *Store:
		ms = x.memStore
	case *memStore:
		ms = x
	default:
		return fmt.Errorf("SetLegacyGamePresets: store is %T, want *memstore.Store", st)
	}
	return ms.write(func() (bool, error) {
		g, ok := ms.games.Games[id]
		if !ok {
			return false, fmt.Errorf("%w: game %d", errtext.ErrNotFound, id)
		}
		oldBytes := g.bytes
		g.Game.Settings.NarratorMode = mode
		g.Game.Settings.Presets = bundle
		g.bytes = gameRecBytes(g)
		ms.gamesBytes += g.bytes - oldBytes
		return true, nil
	})
}
