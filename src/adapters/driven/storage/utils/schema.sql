CREATE TABLE games (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    world_name TEXT NOT NULL DEFAULT 'default',
    world_key TEXT NOT NULL DEFAULT 'default',
    name TEXT NOT NULL DEFAULT 'Unnamed',
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    persona_key TEXT NOT NULL DEFAULT '',
    narrator_mode TEXT NOT NULL DEFAULT 'novel',
    -- The narration path reads Perspective and Tense from the Game, so these copies from the World are live data.
    narrative_perspective TEXT NOT NULL DEFAULT 'third',
    narrative_tense TEXT NOT NULL DEFAULT 'past',
    active_system_prompt_preset_id TEXT NOT NULL DEFAULT 'system_default',
    active_quantifier_prompt_preset_id TEXT NOT NULL DEFAULT 'quantifier_default',
    active_impersonate_prompt_preset_id TEXT NOT NULL DEFAULT 'impersonate_default',
    options_always_on INTEGER NOT NULL DEFAULT 0,
    active_options_prompt_preset_id TEXT NOT NULL DEFAULT 'options_default',
    -- Separate from the stable generated `name`, so a rename never disturbs the uniqueness scan.
    display_name TEXT NOT NULL DEFAULT '',
    failure TEXT,
    authors_note TEXT NOT NULL DEFAULT '',
    active_objective_check_prompt_preset_id TEXT NOT NULL DEFAULT 'objective_check_default'
);

CREATE TABLE llm_messages (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    agent_name TEXT NOT NULL,
    backend_name TEXT NOT NULL,
    model_name TEXT NOT NULL,
    raw_request_json TEXT NOT NULL,
    raw_response_json TEXT NOT NULL,
    parsed_response TEXT NOT NULL,
    error_message TEXT,
    created_at TEXT NOT NULL,
    game_id INTEGER REFERENCES games(id) ON DELETE CASCADE,
    call_kind TEXT,
    unprompted_entries TEXT NOT NULL DEFAULT '[]'
);

CREATE INDEX idx_llm_messages_created_at ON llm_messages(created_at DESC);

CREATE TABLE prompt_presets (
    id TEXT PRIMARY KEY,
    name TEXT NOT NULL,
    preset_type TEXT NOT NULL,
    role TEXT,
    instructions TEXT,
    writing_style TEXT,
    output_format TEXT,
    is_default INTEGER NOT NULL DEFAULT 0,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    allowed_modes TEXT NOT NULL DEFAULT '["novel","interactive_fiction"]',
    parameters TEXT NOT NULL DEFAULT '{}',
    option_count INTEGER,
    response_length TEXT
);

CREATE INDEX idx_prompt_presets_type ON prompt_presets(preset_type);

CREATE TABLE worlds (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    key TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    global_rules TEXT NOT NULL DEFAULT '[]',  -- JSON: Vec<String>
    scenarios TEXT NOT NULL DEFAULT '[]',     -- JSON: Vec<StartingScenario>
    default_scenario_id TEXT,
    default_room_image TEXT,
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    narrator_mode TEXT NOT NULL DEFAULT 'novel',
    narrative_perspective TEXT NOT NULL DEFAULT 'third',
    narrative_tense TEXT NOT NULL DEFAULT 'past',
    options_always_on INTEGER NOT NULL DEFAULT 0,
    triggers TEXT NOT NULL DEFAULT '[]',
    lorebook TEXT NOT NULL DEFAULT '{}',
    objectives TEXT NOT NULL DEFAULT '[]',
    story_frame TEXT NOT NULL DEFAULT '',
    writing_style TEXT NOT NULL DEFAULT ''
);

CREATE TABLE maps (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    world_id INTEGER NOT NULL REFERENCES worlds(id) ON DELETE CASCADE,
    map_data TEXT NOT NULL,  -- JSON: MapDef
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL
);

CREATE INDEX idx_maps_world ON maps(world_id);

CREATE TABLE personas (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    key TEXT NOT NULL UNIQUE,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    personality TEXT NOT NULL DEFAULT '',
    scenario TEXT NOT NULL DEFAULT '',
    example_dialogue TEXT NOT NULL DEFAULT '',
    profile_image TEXT,
    headshot_image TEXT,
    inventory TEXT NOT NULL DEFAULT '[]',  -- JSON: Vec<String>
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    world_id INTEGER REFERENCES worlds(id) ON DELETE CASCADE,
    secrets TEXT NOT NULL DEFAULT ''
);

CREATE INDEX idx_personas_world ON personas(world_id);

CREATE TABLE characters (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    key TEXT NOT NULL,
    world_id INTEGER NOT NULL REFERENCES worlds(id) ON DELETE CASCADE,
    name TEXT NOT NULL,
    description TEXT NOT NULL DEFAULT '',
    personality TEXT NOT NULL DEFAULT '',
    scenario TEXT NOT NULL DEFAULT '',
    example_dialogue TEXT NOT NULL DEFAULT '',
    profile_image TEXT,
    headshot_image TEXT,
    inventory TEXT NOT NULL DEFAULT '[]',      -- JSON: Vec<String>
    relationships TEXT NOT NULL DEFAULT '[]',  -- JSON: Vec<Relationship>
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    secrets TEXT NOT NULL DEFAULT '',
    UNIQUE(key, world_id)
);

CREATE INDEX idx_characters_world ON characters(world_id);

CREATE TABLE deleted_seeds (
    kind TEXT NOT NULL CHECK (kind IN ('world', 'character', 'persona')),
    world_key TEXT NOT NULL DEFAULT '',
    record_key TEXT NOT NULL,
    deleted_at TEXT NOT NULL,
    PRIMARY KEY (kind, world_key, record_key)
);

CREATE TABLE settings (
    id INTEGER PRIMARY KEY CHECK (id = 1),
    connections TEXT NOT NULL DEFAULT '[]',  -- JSON: Vec<Connection>
    narration_connection_id TEXT NOT NULL DEFAULT 'openrouter-gpt-4o-mini',
    quantifier_connection_id TEXT NOT NULL DEFAULT 'openrouter-gpt-4o-mini',
    text_check TEXT NOT NULL DEFAULT '{}',   -- JSON: TextCheckSettings
    agents TEXT NOT NULL DEFAULT '[]',       -- JSON: Vec<AgentConfig>
    created_at TEXT NOT NULL,
    updated_at TEXT NOT NULL,
    mode_preset_registry TEXT NOT NULL DEFAULT '{}',
    active_options_prompt_preset_id TEXT NOT NULL DEFAULT 'options_default',
    impersonate_connection_id TEXT,
    options_connection_id TEXT,
    objective_check_connection_id TEXT
);

-- The dock is a table of its own, because the Game settings Save writes the Game
-- record while a plain Job runs.
CREATE TABLE game_docks (
    game_id INTEGER PRIMARY KEY REFERENCES games(id) ON DELETE CASCADE,
    offered TEXT NOT NULL DEFAULT '[]',
    notice TEXT
);

CREATE TABLE messages (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    game_id INTEGER NOT NULL DEFAULT 1 REFERENCES games(id) ON DELETE CASCADE,
    message_type TEXT NOT NULL,
    kind TEXT NOT NULL,
    timestamp TEXT NOT NULL,
    active_swipe_index INTEGER NOT NULL DEFAULT 0
);

CREATE INDEX idx_messages_game_id ON messages(game_id, id);

CREATE TABLE message_swipes (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    message_id INTEGER NOT NULL REFERENCES messages(id) ON DELETE CASCADE,
    swipe_index INTEGER NOT NULL,
    text TEXT NOT NULL,
    event_header TEXT,
    impersonated INTEGER NOT NULL DEFAULT 0,
    guide_text TEXT,
    impersonate_direction TEXT,
    state TEXT NOT NULL,
    maker TEXT NOT NULL,
    UNIQUE(message_id, swipe_index)
);

-- A list that grows cannot live in the Swipe state, which every Swipe copies. The
-- entries hang on the Swipe whose cut wrote them.
CREATE TABLE memory_entries (
    id INTEGER PRIMARY KEY AUTOINCREMENT,
    swipe_id INTEGER NOT NULL REFERENCES message_swipes(id) ON DELETE CASCADE,
    position INTEGER NOT NULL,
    from_message INTEGER NOT NULL,
    to_message INTEGER NOT NULL,
    story_time TEXT NOT NULL,
    place TEXT NOT NULL,
    took_part TEXT NOT NULL,
    others TEXT NOT NULL,
    what_happened TEXT NOT NULL,
    UNIQUE(swipe_id, position)
);

CREATE INDEX idx_llm_messages_game ON llm_messages(game_id);

-- Role health reads the newest LLM message of each Role.
CREATE INDEX idx_llm_messages_agent_created_at ON llm_messages(agent_name, created_at DESC);
