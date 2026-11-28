//! [DOC: docs/diataxis/reference/narrative/agent_system.md]
//! Options agent type definitions

use crate::application::agents::room_context::AgentRoomContext;

#[derive(Clone)]
pub struct OptionsPromptContext<'a> {
    pub room_context: AgentRoomContext<'a>,
    pub options_prompt_override: Option<String>,
    pub option_count: u32,
}
