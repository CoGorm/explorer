#!/usr/bin/env bash
# Claude Code Stop hook (wired up in .claude/settings.json): when Claude
# tries to finish, run the checks; if they fail, send Claude back to fix them.
input=$(cat)
dir="${CLAUDE_PROJECT_DIR:-$(cd "$(dirname "$0")/.." && pwd)}"
if out=$("$dir/scripts/verify.sh" 2>&1); then
  exit 0
fi
# Claude already went back once for this hook: let it stop rather than loop
# forever, but still show what is failing.
if printf '%s' "$input" | grep -Eq '"stop_hook_active"[[:space:]]*:[[:space:]]*true'; then
  printf 'Verification still failing:\n%s\n' "$(printf '%s\n' "$out" | tail -n 40)" >&2
  exit 0
fi
printf 'Verification failed. Fix these before finishing:\n%s\n' "$(printf '%s\n' "$out" | tail -n 40)" >&2
exit 2
