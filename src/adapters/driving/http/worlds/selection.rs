//! [DOC: docs/diataxis/reference/frontend/dashboard.md]

/// [TRIVIAL_ENUM]
#[derive(Debug, Clone, Copy, PartialEq, Eq)]
pub enum WorldGroupKind {
    Characters,
    Personas,
    Triggers,
}

impl WorldGroupKind {
    fn segment(self) -> &'static str {
        match self {
            Self::Characters => "characters",
            Self::Personas => "personas",
            Self::Triggers => "triggers",
        }
    }
}

#[derive(Debug, Clone, PartialEq, Eq)]
pub enum WorldsSelection {
    /// A World node (`world:<world_key>`).
    World(String),
    /// One of a World's three groups (`world:<world_key>:characters|personas|triggers`).
    WorldGroup {
        world_key: String,
        group: WorldGroupKind,
    },
    /// A Character inside a World (`world:<world_key>:character:<character_id>`).
    Character {
        world_key: String,
        character_id: String,
    },
    /// A World Persona inside a World (`world:<world_key>:persona:<persona_key>`).
    WorldPersona {
        world_key: String,
        persona_key: String,
    },
    /// A Trigger inside a World (`world:<world_key>:trigger:<trigger_key>`).
    Trigger {
        world_key: String,
        trigger_key: String,
    },
    /// The Free Personas node (`free`).
    FreePersonas,
    /// A Free Persona (`free:persona:<persona_key>`).
    FreePersona(String),
}

impl WorldsSelection {
    pub const FREE_NODE_KEY: &'static str = "free";

    pub fn world_node_key(world_key: &str) -> String {
        format!("world:{}", Self::encode_segment(world_key))
    }

    pub fn character_edit_url(world_key: &str, character_id: &str) -> String {
        format!("/fragment/worlds/{world_key}/characters/{character_id}/edit")
    }

    pub fn persona_edit_url(world_key: Option<&str>, persona_key: &str) -> String {
        match world_key {
            Some(world_key) => {
                format!("/fragment/worlds/{world_key}/personas/{persona_key}/edit")
            }
            None => format!("/fragment/personas/{persona_key}/edit"),
        }
    }

    pub fn encode(&self) -> String {
        match self {
            Self::World(world_key) => Self::world_node_key(world_key),
            Self::WorldGroup { world_key, group } => {
                format!("{}:{}", Self::world_node_key(world_key), group.segment())
            }
            Self::Character {
                world_key,
                character_id,
            } => format!(
                "{}:character:{}",
                Self::world_node_key(world_key),
                Self::encode_segment(character_id)
            ),
            Self::WorldPersona {
                world_key,
                persona_key,
            } => format!(
                "{}:persona:{}",
                Self::world_node_key(world_key),
                Self::encode_segment(persona_key)
            ),
            Self::Trigger {
                world_key,
                trigger_key,
            } => format!(
                "{}:trigger:{}",
                Self::world_node_key(world_key),
                Self::encode_segment(trigger_key)
            ),
            Self::FreePersonas => Self::FREE_NODE_KEY.to_string(),
            Self::FreePersona(persona_key) => {
                format!(
                    "{}:persona:{}",
                    Self::FREE_NODE_KEY,
                    Self::encode_segment(persona_key)
                )
            }
        }
    }

    pub fn parse_query(value: Option<&str>) -> Result<Option<Self>, String> {
        let Some(raw) = value else { return Ok(None) };
        let parts: Vec<&str> = raw.split(':').collect();
        let parsed = match parts.as_slice() {
            ["free"] => Self::FreePersonas,
            ["free", "persona", key] => Self::FreePersona(Self::decode_key(raw, key)?),
            ["world", world_key] => Self::World(Self::decode_key(raw, world_key)?),
            ["world", world_key, "characters"] => Self::WorldGroup {
                world_key: Self::decode_key(raw, world_key)?,
                group: WorldGroupKind::Characters,
            },
            ["world", world_key, "personas"] => Self::WorldGroup {
                world_key: Self::decode_key(raw, world_key)?,
                group: WorldGroupKind::Personas,
            },
            ["world", world_key, "triggers"] => Self::WorldGroup {
                world_key: Self::decode_key(raw, world_key)?,
                group: WorldGroupKind::Triggers,
            },
            ["world", world_key, "character", character_id] => Self::Character {
                world_key: Self::decode_key(raw, world_key)?,
                character_id: Self::decode_key(raw, character_id)?,
            },
            ["world", world_key, "persona", persona_key] => Self::WorldPersona {
                world_key: Self::decode_key(raw, world_key)?,
                persona_key: Self::decode_key(raw, persona_key)?,
            },
            ["world", world_key, "trigger", trigger_key] => Self::Trigger {
                world_key: Self::decode_key(raw, world_key)?,
                trigger_key: Self::decode_key(raw, trigger_key)?,
            },
            _ => return Err(Self::malformed(raw)),
        };
        Ok(Some(parsed))
    }

    pub fn world_key(&self) -> Option<&str> {
        match self {
            Self::World(world_key)
            | Self::WorldGroup { world_key, .. }
            | Self::Character { world_key, .. }
            | Self::WorldPersona { world_key, .. }
            | Self::Trigger { world_key, .. } => Some(world_key),
            Self::FreePersonas | Self::FreePersona(_) => None,
        }
    }

    pub fn is_free(&self) -> bool {
        matches!(self, Self::FreePersonas | Self::FreePersona(_))
    }

    fn encode_segment(segment: &str) -> String {
        const HEX: &[u8; 16] = b"0123456789ABCDEF";
        let mut out = String::with_capacity(segment.len());
        for byte in segment.as_bytes() {
            if matches!(byte, b'A'..=b'Z' | b'a'..=b'z' | b'0'..=b'9' | b'-' | b'_' | b'.' | b'~') {
                out.push(*byte as char);
            } else {
                out.push('%');
                out.push(HEX[(byte >> 4) as usize] as char);
                out.push(HEX[(byte & 0x0F) as usize] as char);
            }
        }
        out
    }

    fn decode_key(raw: &str, segment: &str) -> Result<String, String> {
        let bytes = segment.as_bytes();
        let mut decoded = Vec::with_capacity(bytes.len());
        let mut i = 0;
        while i < bytes.len() {
            if bytes[i] == b'%' {
                let hi = bytes
                    .get(i + 1)
                    .and_then(|b| (*b as char).to_digit(16))
                    .ok_or_else(|| Self::malformed(raw))?;
                let lo = bytes
                    .get(i + 2)
                    .and_then(|b| (*b as char).to_digit(16))
                    .ok_or_else(|| Self::malformed(raw))?;
                decoded.push(((hi << 4) | lo) as u8);
                i += 3;
            } else {
                decoded.push(bytes[i]);
                i += 1;
            }
        }
        let text = String::from_utf8(decoded).map_err(|_| Self::malformed(raw))?;
        if text.is_empty() {
            return Err(Self::malformed(raw));
        }
        Ok(text)
    }

    fn malformed(raw: &str) -> String {
        format!("worlds_selection \"{raw}\" is not a valid Worlds tree selection")
    }
}
