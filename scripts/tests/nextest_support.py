"""Shared answers of a fake ``cargo nextest list --list-type binaries-only`` build, for the tests of
``build.py`` and of the mutation run's cargo shim."""

BINARIES_METADATA = '{"rust-build-meta":{},"rust-binaries":{}}'

# The (rc, stdout, stderr) of a green build: it prints the binaries metadata.
DEFAULT_BUILD_ANSWER = (0, BINARIES_METADATA + "\n", "")
