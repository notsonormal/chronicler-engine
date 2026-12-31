package sqlite

const catalogSQL = `
CREATE TABLE settings (
    id               INTEGER PRIMARY KEY CHECK (id = 1),
    slot_narration   TEXT NOT NULL,
    slot_quantifier  TEXT NOT NULL,
    slot_impersonate TEXT NOT NULL DEFAULT '',
    slot_options     TEXT NOT NULL DEFAULT '',
    text_check_mode  TEXT NOT NULL DEFAULT '',
    ignored_words    TEXT NOT NULL DEFAULT 'null' CHECK (json_valid(ignored_words)),
    agents           TEXT NOT NULL DEFAULT 'null' CHECK (json_valid(agents))
);
CREATE TABLE connections (
    id                  TEXT PRIMARY KEY CHECK (id <> ''),
    position            INTEGER NOT NULL UNIQUE,
    name                TEXT NOT NULL CHECK (name <> ''),
    name_key            TEXT NOT NULL UNIQUE,
    provider            TEXT NOT NULL,
    model               TEXT NOT NULL,
    api_key             TEXT NOT NULL,
    base_url            TEXT NOT NULL,
    single_user_message INTEGER NOT NULL CHECK (single_user_message IN (0,1)),
    max_context_tokens  INTEGER NOT NULL,
    max_history_tokens  INTEGER NOT NULL,
    max_output_tokens   INTEGER NOT NULL,
    call_timeout_secs   INTEGER NOT NULL,
    reasoning_effort    TEXT NOT NULL,
    provider_order      TEXT NOT NULL CHECK (json_valid(provider_order)),
    pin_provider_order  INTEGER NOT NULL CHECK (pin_provider_order IN (0,1))
);
CREATE TABLE mode_defaults (
    mode               TEXT PRIMARY KEY,
    system_preset      TEXT NOT NULL DEFAULT '',
    quantifier_preset  TEXT NOT NULL DEFAULT '',
    impersonate_preset TEXT NOT NULL DEFAULT '',
    options_preset     TEXT NOT NULL DEFAULT ''
);
CREATE TABLE presets (
    id              TEXT PRIMARY KEY CHECK (id <> ''),
    name            TEXT NOT NULL,
    kind            TEXT NOT NULL CHECK (kind IN ('System','Quantifier','Impersonate','Options')),
    role            TEXT NOT NULL,
    instructions    TEXT NOT NULL,
    writing_style   TEXT NOT NULL,
    output_format   TEXT NOT NULL,
    allowed_modes   TEXT NOT NULL CHECK (json_valid(allowed_modes)),
    option_count    INTEGER,
    response_length TEXT NOT NULL DEFAULT '' CHECK (response_length IN ('','flexible','short','moderate','long'))
);
CREATE TABLE worlds (
    world_key           TEXT PRIMARY KEY CHECK (world_key <> ''),
    name                TEXT NOT NULL,
    description         TEXT NOT NULL,
    global_rules        TEXT NOT NULL CHECK (json_valid(global_rules)),
    default_room_image  TEXT NOT NULL,
    default_scenario_id TEXT NOT NULL,
    narrator_mode       TEXT NOT NULL,
    perspective         TEXT NOT NULL,
    tense               TEXT NOT NULL,
    options_always_on   INTEGER NOT NULL CHECK (options_always_on IN (0,1)),
    map_json            TEXT NOT NULL CHECK (json_valid(map_json)),
    scenarios           TEXT NOT NULL CHECK (json_valid(scenarios)),
    triggers            TEXT NOT NULL CHECK (json_valid(triggers)),
    lorebook            TEXT NOT NULL CHECK (json_valid(lorebook)),
    objectives          TEXT NOT NULL CHECK (json_valid(objectives))
);
CREATE TABLE characters (
    world_key        TEXT NOT NULL CHECK (world_key <> ''),
    id               TEXT NOT NULL CHECK (id <> ''),
    name             TEXT NOT NULL,
    description      TEXT NOT NULL,
    personality      TEXT NOT NULL,
    scenario         TEXT NOT NULL,
    secrets          TEXT NOT NULL,
    example_dialogue TEXT NOT NULL,
    inventory        TEXT NOT NULL CHECK (json_valid(inventory)),
    relationships    TEXT NOT NULL CHECK (json_valid(relationships)),
    profile_image    TEXT NOT NULL,
    headshot_image   TEXT NOT NULL,
    PRIMARY KEY (world_key, id)
);
CREATE INDEX characters_profile ON characters(profile_image);
CREATE INDEX characters_headshot ON characters(headshot_image);
CREATE TABLE personas (
    persona_key      TEXT PRIMARY KEY CHECK (persona_key <> ''),
    world_key        TEXT NOT NULL,
    name             TEXT NOT NULL,
    description      TEXT NOT NULL,
    personality      TEXT NOT NULL,
    scenario         TEXT NOT NULL,
    secrets          TEXT NOT NULL,
    example_dialogue TEXT NOT NULL,
    inventory        TEXT NOT NULL CHECK (json_valid(inventory)),
    relationships    TEXT NOT NULL CHECK (json_valid(relationships)),
    profile_image    TEXT NOT NULL,
    headshot_image   TEXT NOT NULL
);
CREATE INDEX personas_world ON personas(world_key);
CREATE INDEX personas_profile ON personas(profile_image);
CREATE INDEX personas_headshot ON personas(headshot_image);
CREATE TABLE tombstones (
    kind  TEXT NOT NULL CHECK (kind IN ('world','character','persona')),
    scope TEXT NOT NULL DEFAULT '',
    id    TEXT NOT NULL,
    PRIMARY KEY (kind, scope, id)
) WITHOUT ROWID;
CREATE TABLE images (
    hash      TEXT PRIMARY KEY CHECK (length(hash) = 64),
    mime_type TEXT NOT NULL CHECK (mime_type IN ('image/png','image/jpeg','image/webp')),
    data      BLOB NOT NULL CHECK (length(data) > 0)
);
`

const gamesSQL = `
CREATE TABLE games (
    id                 INTEGER PRIMARY KEY AUTOINCREMENT,
    world_key          TEXT NOT NULL,
    persona_key        TEXT NOT NULL,
    name               TEXT NOT NULL UNIQUE CHECK (trim(name) <> ''),
    display_name       TEXT NOT NULL CHECK (trim(display_name) <> ''),
    created_at         TEXT NOT NULL,
    updated_at         TEXT NOT NULL,
    narrator_mode      TEXT NOT NULL,
    perspective        TEXT NOT NULL,
    tense              TEXT NOT NULL,
    preset_system      TEXT NOT NULL,
    preset_quantifier  TEXT NOT NULL,
    preset_impersonate TEXT NOT NULL,
    preset_options     TEXT NOT NULL,
    options_always_on  INTEGER NOT NULL CHECK (options_always_on IN (0,1)),
    authors_note       TEXT NOT NULL,
    failure_line       TEXT,
    failure_raw        TEXT,
    CHECK ((failure_line IS NULL) = (failure_raw IS NULL))
);
CREATE INDEX games_recent ON games(updated_at DESC, id DESC);
CREATE INDEX games_world ON games(world_key);
CREATE INDEX games_persona ON games(persona_key);
CREATE TABLE active_game (
    id      INTEGER PRIMARY KEY CHECK (id = 1),
    game_id INTEGER NOT NULL
);
CREATE TABLE docks (
    game_id      INTEGER PRIMARY KEY REFERENCES games(id) ON DELETE CASCADE,
    offered      TEXT NOT NULL CHECK (json_valid(offered)),
    failure_line TEXT,
    failure_raw  TEXT,
    CHECK ((failure_line IS NULL) = (failure_raw IS NULL))
);
CREATE TABLE messages (
    id                 INTEGER PRIMARY KEY AUTOINCREMENT,
    game_id            INTEGER NOT NULL REFERENCES games(id) ON DELETE CASCADE,
    kind               TEXT NOT NULL CHECK (kind IN ('opening_narration','typed_input','impersonate_input','narration','event_narration')),
    timestamp          TEXT NOT NULL,
    active_swipe_index INTEGER NOT NULL DEFAULT 0 CHECK (active_swipe_index >= 0),
    FOREIGN KEY (id, active_swipe_index) REFERENCES swipes(message_id, idx) DEFERRABLE INITIALLY DEFERRED
);
CREATE INDEX messages_game ON messages(game_id, id);
CREATE TABLE swipes (
    message_id            INTEGER NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
    idx                   INTEGER NOT NULL CHECK (idx >= 0),
    text                  TEXT NOT NULL,
    has_event             INTEGER NOT NULL CHECK (has_event IN (0,1)),
    event_trigger_key     TEXT NOT NULL,
    event_name            TEXT NOT NULL,
    event_direction       TEXT NOT NULL,
    guide_direction       TEXT NOT NULL,
    impersonate_direction TEXT NOT NULL,
    state                 TEXT NOT NULL CHECK (json_valid(state)),
    PRIMARY KEY (message_id, idx)
);
CREATE TRIGGER swipes_contiguous BEFORE INSERT ON swipes
WHEN NEW.idx <> (SELECT COUNT(*) FROM swipes WHERE message_id = NEW.message_id)
BEGIN
    SELECT RAISE(ABORT, 'swipe indices must be contiguous');
END;
CREATE TABLE rewrite_chats (
    message_id INTEGER PRIMARY KEY REFERENCES messages(id) ON DELETE CASCADE
);
CREATE TABLE rewrite_requests (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    message_id  INTEGER NOT NULL REFERENCES rewrite_chats(message_id) ON DELETE CASCADE,
    seq         INTEGER NOT NULL CHECK (seq >= 0),
    text        TEXT NOT NULL,
    shown_draft INTEGER NOT NULL DEFAULT -1 CHECK (shown_draft >= -1),
    UNIQUE (message_id, seq)
);
CREATE TABLE rewrite_drafts (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    request_id INTEGER NOT NULL REFERENCES rewrite_requests(id) ON DELETE CASCADE,
    seq        INTEGER NOT NULL CHECK (seq >= 0),
    text       TEXT NOT NULL,
    used       INTEGER NOT NULL DEFAULT 0 CHECK (used IN (0,1)),
    created_at TEXT NOT NULL,
    UNIQUE (request_id, seq)
);
CREATE TABLE memory_entries (
    id                 INTEGER PRIMARY KEY AUTOINCREMENT,
    game_id            INTEGER NOT NULL REFERENCES games(id) ON DELETE CASCADE,
    owning_message_id  INTEGER NOT NULL,
    owning_swipe_index INTEGER NOT NULL,
    first_message_id   INTEGER NOT NULL,
    last_message_id    INTEGER NOT NULL,
    story_time         TEXT NOT NULL,
    place              TEXT NOT NULL,
    took_part          TEXT NOT NULL CHECK (json_valid(took_part)),
    others             TEXT NOT NULL CHECK (json_valid(others)),
    what_happened      TEXT NOT NULL,
    position           INTEGER NOT NULL,
    FOREIGN KEY (owning_message_id, owning_swipe_index) REFERENCES swipes(message_id, idx) ON DELETE CASCADE
);
CREATE INDEX memory_owner ON memory_entries(owning_message_id, owning_swipe_index, position, id);
CREATE INDEX memory_game ON memory_entries(game_id);
CREATE TABLE card_changes (
    id                 INTEGER PRIMARY KEY AUTOINCREMENT,
    game_id            INTEGER NOT NULL REFERENCES games(id) ON DELETE CASCADE,
    owning_message_id  INTEGER,
    owning_swipe_index INTEGER,
    origin             TEXT NOT NULL CHECK (origin IN ('memory_writer','player')),
    source_message_id  INTEGER NOT NULL,
    target_kind        TEXT NOT NULL CHECK (target_kind IN ('character','persona')),
    target_id          TEXT NOT NULL,
    target_name        TEXT NOT NULL,
    field              TEXT NOT NULL CHECK (field IN ('role','scenario','secrets','relationship')),
    partner_kind       TEXT NOT NULL CHECK (partner_kind IN ('','character','persona')),
    partner_id         TEXT NOT NULL,
    partner_name       TEXT NOT NULL,
    replaced_text      TEXT NOT NULL,
    new_text           TEXT NOT NULL,
    created_at         TEXT NOT NULL,
    CHECK ((owning_message_id IS NULL) = (owning_swipe_index IS NULL)),
    FOREIGN KEY (owning_message_id, owning_swipe_index) REFERENCES swipes(message_id, idx) ON DELETE CASCADE
);
CREATE INDEX card_changes_owner ON card_changes(owning_message_id, owning_swipe_index);
CREATE INDEX card_changes_game ON card_changes(game_id, created_at, id);
`

const llmSQL = `
CREATE TABLE llm_messages (
    id                 INTEGER PRIMARY KEY AUTOINCREMENT,
    game_id            INTEGER REFERENCES games(id) ON DELETE CASCADE,
    role               TEXT NOT NULL CHECK (role IN ('narrator','quantifier','options','trigger','memory')),
    kind               TEXT NOT NULL CHECK (kind IN ('narration','impersonate','event','quantifier','options','story_memory','rewrite')),
    connection_name    TEXT NOT NULL,
    provider           TEXT NOT NULL,
    model              TEXT NOT NULL,
    called_at          TEXT NOT NULL,
    raw_request        BLOB,
    raw_response       BLOB,
    parsed_text        TEXT NOT NULL,
    error_text         TEXT NOT NULL,
    unprompted_entries TEXT CHECK (unprompted_entries IS NULL OR json_valid(unprompted_entries))
);
CREATE INDEX llm_messages_game ON llm_messages(game_id, id DESC);
CREATE INDEX llm_messages_role ON llm_messages(role, id DESC);
`

// SQLite cannot alter a CHECK constraint in place.
const objectiveCheckSQL = `
ALTER TABLE settings ADD COLUMN slot_objective_check TEXT NOT NULL DEFAULT '';
ALTER TABLE mode_defaults ADD COLUMN objective_check_preset TEXT NOT NULL DEFAULT 'objective_check_default';
ALTER TABLE games ADD COLUMN preset_objective_check TEXT NOT NULL DEFAULT 'objective_check_default';

ALTER TABLE presets RENAME TO presets_before;
CREATE TABLE presets (
    id              TEXT PRIMARY KEY CHECK (id <> ''),
    name            TEXT NOT NULL,
    kind            TEXT NOT NULL CHECK (kind IN ('System','Quantifier','ObjectiveCheck','Impersonate','Options')),
    role            TEXT NOT NULL,
    instructions    TEXT NOT NULL,
    writing_style   TEXT NOT NULL,
    output_format   TEXT NOT NULL,
    allowed_modes   TEXT NOT NULL CHECK (json_valid(allowed_modes)),
    option_count    INTEGER,
    response_length TEXT NOT NULL DEFAULT '' CHECK (response_length IN ('','flexible','short','moderate','long')),
    parameters      TEXT NOT NULL DEFAULT '{}' CHECK (json_valid(parameters))
);

DROP INDEX llm_messages_game;
DROP INDEX llm_messages_role;
ALTER TABLE llm_messages RENAME TO llm_messages_before;
CREATE TABLE llm_messages (
    id                 INTEGER PRIMARY KEY AUTOINCREMENT,
    game_id            INTEGER REFERENCES games(id) ON DELETE CASCADE,
    role               TEXT NOT NULL CHECK (role IN ('narrator','quantifier','objective_check','options','trigger','memory')),
    kind               TEXT NOT NULL CHECK (kind IN ('narration','impersonate','event','quantifier','objective_check','options','story_memory','rewrite')),
    connection_name    TEXT NOT NULL,
    provider           TEXT NOT NULL,
    model              TEXT NOT NULL,
    called_at          TEXT NOT NULL,
    raw_request        BLOB,
    raw_response       BLOB,
    parsed_text        TEXT NOT NULL,
    error_text         TEXT NOT NULL,
    unprompted_entries TEXT CHECK (unprompted_entries IS NULL OR json_valid(unprompted_entries))
);
CREATE INDEX llm_messages_game ON llm_messages(game_id, id DESC);
CREATE INDEX llm_messages_role ON llm_messages(role, id DESC);
`

const llmDurationSQL = `
ALTER TABLE llm_messages ADD COLUMN duration_ms INTEGER NOT NULL DEFAULT 0 CHECK (duration_ms >= 0);
`

// Rebuild worlds rather than DROP COLUMN because global_rules carries a CHECK constraint.
const dropWorldGlobalRulesSQL = `
CREATE TABLE worlds_new (
    world_key           TEXT PRIMARY KEY CHECK (world_key <> ''),
    name                TEXT NOT NULL,
    description         TEXT NOT NULL,
    default_room_image  TEXT NOT NULL,
    default_scenario_id TEXT NOT NULL,
    narrator_mode       TEXT NOT NULL,
    perspective         TEXT NOT NULL,
    tense               TEXT NOT NULL,
    options_always_on   INTEGER NOT NULL CHECK (options_always_on IN (0,1)),
    map_json            TEXT NOT NULL CHECK (json_valid(map_json)),
    scenarios           TEXT NOT NULL CHECK (json_valid(scenarios)),
    triggers            TEXT NOT NULL CHECK (json_valid(triggers)),
    lorebook            TEXT NOT NULL CHECK (json_valid(lorebook)),
    objectives          TEXT NOT NULL CHECK (json_valid(objectives)),
    story_frame         TEXT NOT NULL DEFAULT '',
    writing_style       TEXT NOT NULL DEFAULT ''
);
INSERT INTO worlds_new (
    world_key, name, description, default_room_image, default_scenario_id,
    narrator_mode, perspective, tense, options_always_on,
    map_json, scenarios, triggers, lorebook, objectives, story_frame, writing_style
)
SELECT
    world_key, name, description, default_room_image, default_scenario_id,
    narrator_mode, perspective, tense, options_always_on,
    map_json, scenarios, triggers, lorebook, objectives, story_frame, writing_style
FROM worlds;
DROP TABLE worlds;
ALTER TABLE worlds_new RENAME TO worlds;
`

const rewriteChatPerSwipeSQL = `
ALTER TABLE rewrite_drafts RENAME TO rewrite_drafts_before_per_swipe;
ALTER TABLE rewrite_requests RENAME TO rewrite_requests_before_per_swipe;
CREATE TABLE rewrite_requests (
    id          INTEGER PRIMARY KEY AUTOINCREMENT,
    message_id  INTEGER NOT NULL,
    swipe_idx   INTEGER NOT NULL CHECK (swipe_idx >= 0),
    seq         INTEGER NOT NULL CHECK (seq >= 0),
    text        TEXT NOT NULL,
    shown_draft INTEGER NOT NULL DEFAULT -1 CHECK (shown_draft >= -1),
    UNIQUE (message_id, swipe_idx, seq),
    FOREIGN KEY (message_id, swipe_idx) REFERENCES swipes(message_id, idx) ON DELETE CASCADE
);
CREATE TABLE rewrite_drafts (
    id         INTEGER PRIMARY KEY AUTOINCREMENT,
    request_id INTEGER NOT NULL REFERENCES rewrite_requests(id) ON DELETE CASCADE,
    seq        INTEGER NOT NULL CHECK (seq >= 0),
    text       TEXT NOT NULL,
    used       INTEGER NOT NULL DEFAULT 0 CHECK (used IN (0,1)),
    created_at TEXT NOT NULL,
    UNIQUE (request_id, seq)
);
INSERT INTO rewrite_requests(id, message_id, swipe_idx, seq, text, shown_draft)
SELECT r.id, r.message_id, m.active_swipe_index, r.seq, r.text, r.shown_draft
FROM rewrite_requests_before_per_swipe r JOIN messages m ON m.id = r.message_id;
INSERT INTO rewrite_drafts(id, request_id, seq, text, used, created_at)
SELECT id, request_id, seq, text, used, created_at FROM rewrite_drafts_before_per_swipe;
DROP TABLE rewrite_drafts_before_per_swipe;
DROP TABLE rewrite_requests_before_per_swipe;
DROP TABLE rewrite_chats;
`

const playerChangesAndUndoneSQL = `
DROP INDEX card_changes_owner;
DROP INDEX card_changes_game;
ALTER TABLE card_changes RENAME TO card_changes_before;
CREATE TABLE card_changes (
    id                 INTEGER PRIMARY KEY AUTOINCREMENT,
    game_id            INTEGER NOT NULL REFERENCES games(id) ON DELETE CASCADE,
    owning_message_id  INTEGER NOT NULL,
    owning_swipe_index INTEGER NOT NULL,
    origin             TEXT NOT NULL CHECK (origin = 'memory_writer'),
    source_message_id  INTEGER NOT NULL,
    target_kind        TEXT NOT NULL CHECK (target_kind IN ('character','persona')),
    target_id          TEXT NOT NULL,
    target_name        TEXT NOT NULL,
    field              TEXT NOT NULL CHECK (field IN ('role','scenario','secrets','relationship')),
    partner_kind       TEXT NOT NULL CHECK (partner_kind IN ('','character','persona')),
    partner_id         TEXT NOT NULL,
    partner_name       TEXT NOT NULL,
    replaced_text      TEXT NOT NULL,
    new_text           TEXT NOT NULL,
    undone             INTEGER NOT NULL DEFAULT 0 CHECK (undone IN (0,1)),
    created_at         TEXT NOT NULL,
    FOREIGN KEY (owning_message_id, owning_swipe_index) REFERENCES swipes(message_id, idx) ON DELETE CASCADE
);
INSERT INTO card_changes(id,game_id,owning_message_id,owning_swipe_index,origin,source_message_id,target_kind,target_id,target_name,field,partner_kind,partner_id,partner_name,replaced_text,new_text,undone,created_at)
SELECT id,game_id,owning_message_id,owning_swipe_index,origin,source_message_id,target_kind,target_id,target_name,field,partner_kind,partner_id,partner_name,replaced_text,new_text,0,created_at
FROM card_changes_before WHERE origin = 'memory_writer' AND owning_message_id IS NOT NULL AND owning_swipe_index IS NOT NULL;
DROP TABLE card_changes_before;
CREATE INDEX card_changes_owner ON card_changes(owning_message_id, owning_swipe_index);
CREATE INDEX card_changes_game ON card_changes(game_id, created_at, id);

CREATE TABLE player_changes (
    id           INTEGER PRIMARY KEY AUTOINCREMENT,
    game_id      INTEGER NOT NULL REFERENCES games(id) ON DELETE CASCADE,
    target_kind  TEXT NOT NULL CHECK (target_kind IN ('character','persona')),
    target_id    TEXT NOT NULL,
    field        TEXT NOT NULL CHECK (field IN ('description','personality','scenario','example_dialogue','secrets','relationship')),
    partner_kind TEXT NOT NULL CHECK (partner_kind IN ('','character','persona')),
    partner_id   TEXT NOT NULL,
    use_world    INTEGER NOT NULL DEFAULT 0 CHECK (use_world IN (0,1)),
    new_text     TEXT NOT NULL,
    world_text   TEXT NOT NULL,
    created_at   TEXT NOT NULL,
    CHECK ((target_kind = 'persona' AND target_id = '') OR (target_kind = 'character' AND target_id <> '')),
    CHECK ((field = 'relationship') = (partner_kind <> '')),
    CHECK ((partner_kind = 'persona' AND partner_id = '') OR (partner_kind = 'character' AND partner_id <> '') OR (partner_kind = '' AND partner_id = '')),
    UNIQUE (game_id, target_kind, target_id, field, partner_kind, partner_id)
);
CREATE INDEX player_changes_game ON player_changes(game_id, created_at, id);
`

const historyCutsSQL = `
CREATE TABLE history_cuts (
    id                    INTEGER PRIMARY KEY AUTOINCREMENT,
    game_id               INTEGER NOT NULL REFERENCES games(id) ON DELETE CASCADE,
    owning_message_id     INTEGER NOT NULL,
    owning_swipe_index    INTEGER NOT NULL,
    first_left_message_id INTEGER NOT NULL,
    last_left_message_id  INTEGER NOT NULL,
    dropped_lore_ids      TEXT NOT NULL CHECK (json_valid(dropped_lore_ids)),
    dropped_character_ids TEXT NOT NULL CHECK (json_valid(dropped_character_ids)),
    created_at            TEXT NOT NULL,
    FOREIGN KEY (owning_message_id, owning_swipe_index) REFERENCES swipes(message_id, idx) ON DELETE CASCADE
);
CREATE INDEX history_cuts_owner ON history_cuts(owning_message_id, owning_swipe_index, id);
CREATE INDEX history_cuts_game ON history_cuts(game_id, id);
`

const promptPartsAndSwipeLinksSQL = `
ALTER TABLE llm_messages ADD COLUMN prompt_parts TEXT CHECK (prompt_parts IS NULL OR json_valid(prompt_parts));
ALTER TABLE llm_messages ADD COLUMN single_user_message INTEGER NOT NULL DEFAULT 0 CHECK (single_user_message IN (0,1));
ALTER TABLE swipes ADD COLUMN llm_message_id INTEGER;
ALTER TABLE swipes ADD COLUMN edited INTEGER NOT NULL DEFAULT 0 CHECK (edited IN (0,1));
ALTER TABLE rewrite_drafts ADD COLUMN llm_message_id INTEGER;
`

const cardOverlayTypedIDsSQL = `
DROP INDEX card_changes_owner;
DROP INDEX card_changes_game;
ALTER TABLE card_changes RENAME TO card_changes_before;
CREATE TABLE card_changes (
    id                 INTEGER PRIMARY KEY AUTOINCREMENT,
    game_id            INTEGER NOT NULL REFERENCES games(id) ON DELETE CASCADE,
    owning_message_id  INTEGER NOT NULL,
    owning_swipe_index INTEGER NOT NULL,
    origin             TEXT NOT NULL CHECK (origin = 'memory_writer'),
    source_message_id  INTEGER NOT NULL,
    target_kind        TEXT NOT NULL CHECK (target_kind IN ('character','persona')),
    target_id          TEXT NOT NULL,
    target_name        TEXT NOT NULL,
    field              TEXT NOT NULL CHECK (field IN ('role','scenario','secrets','relationship')),
    partner_kind       TEXT NOT NULL CHECK (partner_kind IN ('','character','persona')),
    partner_id         TEXT NOT NULL,
    partner_name       TEXT NOT NULL,
    replaced_text      TEXT NOT NULL,
    new_text           TEXT NOT NULL,
    undone             INTEGER NOT NULL DEFAULT 0 CHECK (undone IN (0,1)),
    created_at         TEXT NOT NULL,
    CHECK ((target_kind = 'persona' AND target_id = '') OR (target_kind = 'character' AND target_id <> '')),
    CHECK ((field = 'relationship') = (partner_kind <> '')),
    CHECK ((partner_kind = 'persona' AND partner_id = '') OR (partner_kind = 'character' AND partner_id <> '') OR (partner_kind = '' AND partner_id = '')),
    CHECK (NOT (field = 'relationship' AND partner_kind = target_kind AND partner_id = target_id)),
    FOREIGN KEY (owning_message_id, owning_swipe_index) REFERENCES swipes(message_id, idx) ON DELETE CASCADE
);
CREATE INDEX card_changes_owner ON card_changes(owning_message_id, owning_swipe_index);
CREATE INDEX card_changes_game ON card_changes(game_id, created_at, id);
`
