package sqlite

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"slices"
	"strings"

	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/errtext"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
)

func uploaded(ref string) bool { return strings.HasPrefix(ref, world.UploadedImagePrefix) }

func checkImages(ctx context.Context, q queryer, cs world.CardSheet) error {
	return checkImageRefs(ctx, q, cs.UploadedImageRefs())
}

func checkImageRefs(ctx context.Context, q queryer, refs []string) error {
	for _, ref := range refs {
		ok, err := exists(ctx, q, "SELECT 1 FROM images WHERE hash=?", strings.TrimPrefix(ref, world.UploadedImagePrefix))
		if err != nil {
			return err
		}
		if !ok {
			return fmt.Errorf("%w: %s", ports.ErrUnknownImage, ref)
		}
	}
	return nil
}

func cardImageUsed(ctx context.Context, q queryer, ref string) (bool, error) {
	return exists(ctx, q,
		"SELECT 1 FROM characters WHERE profile_image=? OR headshot_image=? UNION ALL SELECT 1 FROM personas WHERE profile_image=? OR headshot_image=? LIMIT 1",
		ref, ref, ref, ref)
}

func allWorldImageRefs(ctx context.Context, q queryer) (map[string]bool, error) {
	refs := map[string]bool{}
	err := eachRow(ctx, q, "SELECT "+worldCols+" FROM worlds", nil, func(rows *sql.Rows) error {
		var r worldRow
		if err := rows.Scan(r.dests()...); err != nil {
			return err
		}
		w, err := r.world()
		if err != nil {
			return err
		}
		for _, ref := range world.UploadedImageRefs(w) {
			refs[ref] = true
		}
		return nil
	})
	return refs, err
}

// historyImageUsed reports whether a version or a step of a World names the image.
func historyImageUsed(ctx context.Context, q queryer, ref string) (bool, error) {
	return exists(ctx, q, "SELECT 1 FROM world_history WHERE instr(images, ?)>0 LIMIT 1", ref)
}

// recordImageUsed reports whether a card or the history of a World names the image.
func recordImageUsed(ctx context.Context, q queryer, ref string) (bool, error) {
	used, err := cardImageUsed(ctx, q, ref)
	if err != nil || used {
		return used, err
	}
	return historyImageUsed(ctx, q, ref)
}

func imageUsed(ctx context.Context, q queryer, ref string) (bool, error) {
	used, err := recordImageUsed(ctx, q, ref)
	if err != nil || used {
		return used, err
	}
	foundInWorld := false
	err = eachRow(ctx, q, "SELECT "+worldCols+" FROM worlds", nil, func(rows *sql.Rows) error {
		if foundInWorld {
			return nil
		}
		var r worldRow
		if err := rows.Scan(r.dests()...); err != nil {
			return err
		}
		w, err := r.world()
		if err != nil {
			return err
		}
		if slices.Contains(world.UploadedImageRefs(w), ref) {
			foundInWorld = true
		}
		return nil
	})
	return foundInWorld, err
}

func gcImages(ctx context.Context, q queryer, refs []string) error {
	seen := map[string]bool{}
	var candidates []string
	for _, ref := range refs {
		if !uploaded(ref) || seen[ref] {
			continue
		}
		seen[ref] = true
		candidates = append(candidates, ref)
	}
	if len(candidates) == 0 {
		return nil
	}
	var worldRefs map[string]bool
	for _, ref := range candidates {
		used, err := recordImageUsed(ctx, q, ref)
		if err != nil {
			return err
		}
		if used {
			continue
		}
		if worldRefs == nil {
			worldRefs, err = allWorldImageRefs(ctx, q)
			if err != nil {
				return err
			}
		}
		if worldRefs[ref] {
			continue
		}
		if _, err := q.ExecContext(ctx, "DELETE FROM images WHERE hash=?", strings.TrimPrefix(ref, world.UploadedImagePrefix)); err != nil {
			return err
		}
	}
	return nil
}

func (c *catalogStore) PutImage(ctx context.Context, img world.Image) error {
	if err := img.Validate(); err != nil {
		return bad("%v", err)
	}
	return c.db.write(ctx, func(q queryer) error {
		_, err := q.ExecContext(ctx, "INSERT OR IGNORE INTO images(hash,mime_type,data) VALUES(?,?,?)", img.Hash, img.MIMEType, img.Data)
		return err
	})
}

func loadImage(ctx context.Context, q queryer, hash string) (world.Image, error) {
	img := world.Image{Hash: hash}
	err := q.QueryRowContext(ctx, "SELECT mime_type,data FROM images WHERE hash=?", hash).Scan(&img.MIMEType, &img.Data)
	if errors.Is(err, sql.ErrNoRows) {
		return world.Image{}, fmt.Errorf("%w: image %q", errtext.ErrNotFound, hash)
	}
	return img, err
}

func (c *catalogStore) Image(ctx context.Context, hash string) (world.Image, error) {
	return view(ctx, c.db, func(q queryer) (world.Image, error) {
		return loadImage(ctx, q, hash)
	})
}

func (c *catalogStore) DeleteImage(ctx context.Context, hash string) error {
	return c.db.write(ctx, func(q queryer) error {
		ref := world.UploadedImagePrefix + hash
		used, err := imageUsed(ctx, q, ref)
		if err != nil {
			return err
		}
		if used {
			return nil
		}
		_, err = q.ExecContext(ctx, "DELETE FROM images WHERE hash=?", hash)
		return err
	})
}

func (c *catalogStore) ListImageHashes(ctx context.Context) ([]string, error) {
	return view(ctx, c.db, func(q queryer) ([]string, error) {
		var out []string
		err := eachRow(ctx, q, "SELECT hash FROM images ORDER BY rowid, hash", nil, func(r *sql.Rows) error {
			var hash string
			if err := r.Scan(&hash); err != nil {
				return err
			}
			out = append(out, hash)
			return nil
		})
		return out, err
	})
}
