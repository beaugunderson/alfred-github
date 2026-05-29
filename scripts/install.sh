#!/usr/bin/env bash
set -euo pipefail

BUNDLE_ID="com.beaugunderson.alfred-github"
HERE="$(cd "$(dirname "$0")/.." && pwd)"
BINARY="$HERE/gh-alfred"
PLIST="$HERE/workflow/info.plist"

# Alfred may store its prefs in a synced folder (Dropbox/iCloud). Honor that.
SYNC_FOLDER=$(defaults read com.runningwithcrayons.Alfred-Preferences syncfolder 2>/dev/null || true)
if [[ -n "$SYNC_FOLDER" ]]; then
  # `defaults` may print `~/...`; expand it.
  SYNC_FOLDER="${SYNC_FOLDER/#\~/$HOME}"
  WORKFLOWS_DIR="$SYNC_FOLDER/Alfred.alfredpreferences/workflows"
else
  WORKFLOWS_DIR="$HOME/Library/Application Support/Alfred/Alfred.alfredpreferences/workflows"
fi
echo "Using workflows dir: $WORKFLOWS_DIR"

if [[ ! -f "$BINARY" ]]; then
  echo "Binary not built — run 'make build' first" >&2
  exit 1
fi

if [[ ! -d "$WORKFLOWS_DIR" ]]; then
  echo "Alfred workflows dir not found: $WORKFLOWS_DIR" >&2
  echo "Open Alfred Preferences once, then retry." >&2
  exit 1
fi

# Find existing install by bundleid
target=""
for dir in "$WORKFLOWS_DIR"/user.workflow.*; do
  [[ -d "$dir" ]] || continue
  [[ -f "$dir/info.plist" ]] || continue
  id=$(/usr/libexec/PlistBuddy -c "Print :bundleid" "$dir/info.plist" 2>/dev/null || true)
  if [[ "$id" == "$BUNDLE_ID" ]]; then
    target="$dir"
    break
  fi
done

if [[ -z "$target" ]]; then
  uuid=$(uuidgen)
  target="$WORKFLOWS_DIR/user.workflow.$uuid"
  mkdir -p "$target"
  echo "Creating new workflow at $target"
else
  echo "Updating existing workflow at $target"
fi

cp "$PLIST" "$target/info.plist"
cp "$BINARY" "$target/gh-alfred"
[[ -f "$HERE/workflow/icon.png" ]] && cp "$HERE/workflow/icon.png" "$target/icon.png" || true

echo "Installed. If Alfred is running, you may need to restart it to pick up the new workflow on first install."
