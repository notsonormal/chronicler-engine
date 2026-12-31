package games_test

import (
	"bytes"
	"context"
	"errors"
	"sync"
	"sync/atomic"
	"testing"
	"testing/synctest"

	"github.com/notsonormal/chronicler-engine/internal/adapters/datafiles"
	"github.com/notsonormal/chronicler-engine/internal/adapters/llm/mock"
	"github.com/notsonormal/chronicler-engine/internal/adapters/storage/memstore"
	"github.com/notsonormal/chronicler-engine/internal/application/games"
	"github.com/notsonormal/chronicler-engine/internal/application/jobs"
	"github.com/notsonormal/chronicler-engine/internal/application/jobspec"
	"github.com/notsonormal/chronicler-engine/internal/application/jobsteps"
	"github.com/notsonormal/chronicler-engine/internal/application/observe"
	"github.com/notsonormal/chronicler-engine/internal/application/ports"
	"github.com/notsonormal/chronicler-engine/internal/domain/ident"
	"github.com/notsonormal/chronicler-engine/internal/domain/settings"
	"github.com/notsonormal/chronicler-engine/internal/domain/world"
	"github.com/notsonormal/chronicler-engine/internal/testkit/storetest"
)

var concurrencyTestPNG = []byte("\x89PNG\r\n\x1a\n\x00\x00\x00\rIHDR\x00\x00\x00\x01\x00\x00\x00\x01\x08\x02\x00\x00\x00\x90wS\xde")

type gatingStaticImageReader struct {
	once    sync.Once
	entered chan struct{}
	release <-chan struct{}
}

func (r *gatingStaticImageReader) ReadStaticImage(storedPath string) ([]byte, bool, error) {
	if r.entered != nil {
		r.once.Do(func() {
			close(r.entered)
			<-r.release
		})
	}
	return concurrencyTestPNG, true, nil
}

type gameLifeRecorder struct {
	mu    sync.Mutex
	steps []string
}

func (r *gameLifeRecorder) Step(name string, _ observe.Fields) {
	r.mu.Lock()
	r.steps = append(r.steps, name)
	r.mu.Unlock()
}

func (r *gameLifeRecorder) snapshot() []string {
	r.mu.Lock()
	defer r.mu.Unlock()
	out := make([]string, len(r.steps))
	copy(out, r.steps)
	return out
}

func setupGameConcurrencyHarness(t *testing.T, imgReader *gatingStaticImageReader) (*games.Service, *jobs.Engine, *mock.Model) {
	t.Helper()
	store, err := memstore.Open(ports.Options{Shipped: storetest.SampleShipped(), Clock: fixedClock{}.Now})
	if err != nil {
		t.Fatal(err)
	}
	mdl := mock.New()
	steps := jobsteps.New(
		store,
		func(settings.Connection) (ports.Model, error) { return mdl, nil },
		fixedClock{},
		func(string) string { return "test-key" },
		nil,
	)
	eng := jobs.New(jobspec.Deps{
		Store:       steps.Store(),
		Model:       steps.Model(),
		Clock:       fixedClock{},
		StoryMemory: steps.StoryMemory(),
	})
	t.Cleanup(eng.Close)
	svc := games.New(store, fixedClock{}, eng, nil).WithGameFiles(datafiles.GameFileCodec{}, imgReader)
	return svc, eng, mdl
}

func TestGameExportDoesNotBlockUnrelatedGameJob(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx := context.Background()
		entered := make(chan struct{})
		release := make(chan struct{})
		svc, eng, mdl := setupGameConcurrencyHarness(t, &gatingStaticImageReader{
			entered: entered,
			release: release,
		})

		gameA, err := svc.Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
		if err != nil {
			t.Fatal(err)
		}
		gameB, err := svc.Create(ctx, games.CreateRequest{WorldKey: "cellar", PersonaKey: "zed"})
		if err != nil {
			t.Fatal(err)
		}

		type exportOut struct {
			res games.GameExportResult
			err error
		}
		exportDone := make(chan exportOut, 1)
		go func() {
			res, err := svc.Export(ctx, gameA)
			exportDone <- exportOut{res: res, err: err}
		}()
		<-entered

		// Unrelated Game B must accept and finish its Job while Game A export is blocked on disk I/O.
		if rep := eng.Send(ctx, jobspec.GameRef{Kind: jobspec.NamesGame, Game: gameB}, jobspec.Action{Kind: jobspec.Typed, Text: "Look around."}); rep.Refusal != nil {
			close(release)
			t.Fatalf("Send on Game B refused while Game A exported: %+v", rep.Refusal)
		}
		synctest.Wait()
		if st := eng.Status(ctx, gameB); st.Busy {
			close(release)
			t.Fatalf("Game B still busy while Game A exported: %+v", st)
		}
		select {
		case out := <-exportDone:
			t.Fatalf("Game A export finished before release: %+v", out)
		default:
		}

		close(release)
		out := <-exportDone
		if out.err != nil || len(out.res.Data) == 0 {
			t.Fatalf("Game A export = (len=%d, err=%v), want archive", len(out.res.Data), out.err)
		}

		// Exporting the busy Game itself must still return ErrBusy.
		mdl.Queue("narration", mock.Reply{Text: "Held reply.", Hold: true})
		if rep := eng.Send(ctx, jobspec.GameRef{Kind: jobspec.NamesGame, Game: gameA}, jobspec.Action{Kind: jobspec.Typed, Text: "Wait."}); rep.Refusal != nil {
			t.Fatalf("Send on Game A refused: %+v", rep.Refusal)
		}
		if _, err := svc.Export(ctx, gameA); !errors.Is(err, games.ErrBusy) {
			t.Fatalf("Export while busy = %v, want ErrBusy", err)
		}
		if err := mdl.Release(ctx, "narration"); err != nil {
			t.Fatal(err)
		}
		synctest.Wait()
	})
}

func TestGameImportDoesNotBlockUnrelatedGameJob(t *testing.T) {
	synctest.Test(t, func(t *testing.T) {
		ctx := context.Background()
		exportSvc, _, _ := setupGameConcurrencyHarness(t, &gatingStaticImageReader{})
		sourceGame, err := exportSvc.Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
		if err != nil {
			t.Fatal(err)
		}
		exported, err := exportSvc.Export(ctx, sourceGame)
		if err != nil {
			t.Fatal(err)
		}

		entered := make(chan struct{})
		release := make(chan struct{})
		svc, eng, _ := setupGameConcurrencyHarness(t, &gatingStaticImageReader{
			entered: entered,
			release: release,
		})
		life := &gameLifeRecorder{}
		eng.SetGameLifeObserver(life)

		gameB, err := svc.Create(ctx, games.CreateRequest{WorldKey: "cellar", PersonaKey: "zed"})
		if err != nil {
			t.Fatal(err)
		}

		type importOut struct {
			id  ident.GameID
			err error
		}
		importDone := make(chan importOut, 1)
		go func() {
			id, err := svc.Import(ctx, exported.Data)
			importDone <- importOut{id: id, err: err}
		}()
		<-entered

		// Unrelated Game B must accept and finish its Job while Game A import runs World comparison/disk reads.
		if rep := eng.Send(ctx, jobspec.GameRef{Kind: jobspec.NamesGame, Game: gameB}, jobspec.Action{Kind: jobspec.Typed, Text: "Look around."}); rep.Refusal != nil {
			close(release)
			t.Fatalf("Send on Game B refused while Game A imported: %+v", rep.Refusal)
		}
		synctest.Wait()
		if st := eng.Status(ctx, gameB); st.Busy {
			close(release)
			t.Fatalf("Game B still busy while Game A imported: %+v", st)
		}
		select {
		case out := <-importDone:
			t.Fatalf("Game A import finished before release: %+v", out)
		default:
		}

		close(release)
		out := <-importDone
		if out.err != nil || out.id == 0 {
			t.Fatalf("Game A import = (%d, %v), want created ID", out.id, out.err)
		}
		steps := life.snapshot()
		foundCreate := false
		for _, s := range steps {
			if s == observe.ActCreate {
				foundCreate = true
				break
			}
		}
		if !foundCreate {
			t.Fatalf("game life steps = %v, want %q", steps, observe.ActCreate)
		}
	})
}

type trackingImageStore struct {
	ports.Store
	imageCalls atomic.Int32
}

func (s *trackingImageStore) Image(ctx context.Context, hash string) (world.Image, error) {
	s.imageCalls.Add(1)
	return s.Store.Image(ctx, hash)
}

func TestGameExportResolvesUploadedImagesFromAtomicSnapshotWithoutStoreImageCalls(t *testing.T) {
	t.Parallel()
	ctx := context.Background()
	inner, err := memstore.Open(ports.Options{Shipped: storetest.SampleShipped(), Clock: fixedClock{}.Now})
	if err != nil {
		t.Fatal(err)
	}
	store := &trackingImageStore{Store: inner}
	mdl := mock.New()
	steps := jobsteps.New(
		store,
		func(settings.Connection) (ports.Model, error) { return mdl, nil },
		fixedClock{},
		func(string) string { return "test-key" },
		nil,
	)
	eng := jobs.New(jobspec.Deps{
		Store:       steps.Store(),
		Model:       steps.Model(),
		Clock:       fixedClock{},
		StoryMemory: steps.StoryMemory(),
	})
	t.Cleanup(eng.Close)

	entered := make(chan struct{})
	release := make(chan struct{})
	svc := games.New(store, fixedClock{}, eng, nil).WithGameFiles(datafiles.GameFileCodec{}, &gatingStaticImageReader{
		entered: entered,
		release: release,
	})

	img := storetest.MakeImage(world.ImagePNG, concurrencyTestPNG)
	if err := store.PutImage(ctx, img); err != nil {
		t.Fatal(err)
	}
	bob, err := store.Character(ctx, "tower", "bob")
	if err != nil {
		t.Fatal(err)
	}
	bob.HeadshotImage = world.UploadedImagePrefix + img.Hash
	if err := store.SaveCharacter(ctx, bob); err != nil {
		t.Fatal(err)
	}

	gameID, err := svc.Create(ctx, games.CreateRequest{WorldKey: "tower", PersonaKey: "amy"})
	if err != nil {
		t.Fatal(err)
	}

	type exportOut struct {
		res games.GameExportResult
		err error
	}
	done := make(chan exportOut, 1)
	go func() {
		res, err := svc.Export(ctx, gameID)
		done <- exportOut{res: res, err: err}
	}()
	<-entered

	// Delete the uploaded image reference (triggering store GC) while Export is bundling after HoldGameExport returned.
	bob.HeadshotImage = ""
	if err := store.SaveCharacter(ctx, bob); err != nil {
		close(release)
		t.Fatal(err)
	}
	if _, err := inner.Image(ctx, img.Hash); err == nil {
		close(release)
		t.Fatal("expected image to be GC'd after clearing last reference")
	}

	close(release)
	out := <-done
	if out.err != nil {
		t.Fatalf("Export failed after concurrent image GC: %v", out.err)
	}
	if calls := store.imageCalls.Load(); calls != 0 {
		t.Fatalf("store.Image called %d times during Game Export, want 0", calls)
	}
	gf, err := (datafiles.GameFileCodec{}).DecodeGameFile(out.res.Data)
	if err != nil {
		t.Fatalf("DecodeGameFile: %v", err)
	}
	wantPath := "images/tower/" + img.Hash + ".png"
	if !bytes.Equal(gf.World.Images[wantPath], img.Data) {
		t.Fatalf("exported archive missing or mismatched uploaded image %q", wantPath)
	}
}
