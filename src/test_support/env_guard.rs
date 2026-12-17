use std::sync::{Mutex, MutexGuard};

static API_KEY_ENV_LOCK: Mutex<()> = Mutex::new(());

/// `cargo test --lib` runs the lib suite in one process on parallel threads, so
/// an unguarded `set_var` races any test asserting the variable is unset.
pub struct ApiKeyEnvGuard {
    _lock: MutexGuard<'static, ()>,
    previous_values: Vec<(&'static str, Option<String>)>,
}

impl Default for ApiKeyEnvGuard {
    fn default() -> Self {
        Self::new()
    }
}

impl ApiKeyEnvGuard {
    pub fn new() -> Self {
        Self {
            _lock: API_KEY_ENV_LOCK.lock().unwrap_or_else(|e| e.into_inner()),
            previous_values: Vec::new(),
        }
    }

    /// The machine may hold a real key, so the guard gives the old value back on drop.
    pub fn set(&mut self, name: &'static str, value: &str) {
        self.previous_values.push((name, std::env::var(name).ok()));
        unsafe {
            std::env::set_var(name, value);
        }
    }

    pub fn remove(&mut self, name: &'static str) {
        self.previous_values.push((name, std::env::var(name).ok()));
        unsafe {
            std::env::remove_var(name);
        }
    }
}

impl Drop for ApiKeyEnvGuard {
    fn drop(&mut self) {
        for (name, value) in self.previous_values.drain(..).rev() {
            unsafe {
                match value {
                    Some(value) => std::env::set_var(name, value),
                    None => std::env::remove_var(name),
                }
            }
        }
    }
}
