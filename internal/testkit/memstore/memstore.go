package memstore

import (
	prodmemstore "github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func Open(opts ports.Options) (ports.Store, error) {
	return prodmemstore.OpenWithConfig(prodmemstore.Config{Options: opts})
}

func OpenWithLimit(opts ports.Options, maxBytes int64) (ports.Store, error) {
	return prodmemstore.OpenWithConfig(prodmemstore.Config{Options: opts, MaxBytes: maxBytes})
}

func SetLegacyGamePresets(st ports.Store, id ident.GameID, mode world.NarratorMode, bundle settings.ModePresetBundle) error {
	return prodmemstore.SetLegacyGamePresets(st, id, mode, bundle)
}
