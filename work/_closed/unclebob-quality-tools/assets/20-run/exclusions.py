"""Print the standing exclusions of .config/mutation.toml as NUL-separated cargo-mutants arguments."""
import sys
from pathlib import Path
WT = Path("/workspace/worktrees/chronicler-engine/mutants-matrix")
sys.path.insert(0, str(WT / "scripts"))
from mutation_config import load_config
sys.stdout.write("".join(a + "\0" for a in load_config(WT).cargo_mutants_args()))
