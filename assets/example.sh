#!/usr/bin/env bash
set -euo pipefail
printf 'Host: %s\n' "$(hostname)"
printf 'Working directory: %s\n' "$PWD"
printf 'Available attachments:\n'
find . -maxdepth 1 -type f -print
printf 'Script completed successfully.\n'
