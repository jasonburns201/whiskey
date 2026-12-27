#!/usr/bin/env bash
set -euo pipefail
tag="live-${GITHUB_RUN_ID}-${GITHUB_RUN_ATTEMPT}"
version=$(jq -er '.version | select(test("^[0-9]+[.][0-9]+[.][0-9]+$"))' release/version.json)
node installer/manifest.mjs "$tag" "$RUNNER_TEMP/install.json"
features="$RUNNER_TEMP/whiskey-features.md"
pwsh -NoProfile -File docs/Update-Readme.ps1 -NotesFile "$features"
notes="$RUNNER_TEMP/whiskey-notes.md"
{
  printf 'Download **[Whiskey.exe](https://github.com/%s/releases/download/%s/Whiskey.exe)** and open it. It installs the launcher, runtime, shaders, and supporting libraries.\n\n' "$GITHUB_REPOSITORY" "$tag"
  if [[ "$version" == "1.1.1" ]]; then
    printf '### Automatic updates\n\nReplace your previous Whiskey.exe download once to get the new checkbox. Automatic updates start enabled. Turn them off to stay on your installed version, or choose **Update now & launch** for a one-time check.\n\n'
  fi
  cat "$features"
  printf '\n[Full changelog](https://github.com/%s/blob/%s/CHANGELOG.md)\n' "$GITHUB_REPOSITORY" "$GITHUB_SHA"
} > "$notes"
files=(installer/Whiskey.exe "$RUNNER_TEMP/install.json")
source="source/$version/Whiskey-$version-source.zip"
if [[ -f "$source" ]]; then files+=("$source"); fi
older="source/$version/Whiskey-$version-source-older.zip"
if [[ -f "$older" ]]; then files+=("$older"); fi
gh release create "$tag" "${files[@]}" --draft --target "$GITHUB_SHA" --title "Whiskey $version" --notes-file "$notes"
gh release edit "$tag" --draft=false --latest

# A manual upload may bypass the desktop publisher. Update only the generated
# sections against the current main branch and preserve intervening page edits.
if ! git diff --quiet -- README.md; then
  git restore -- README.md
  for attempt in 1 2 3; do
    git fetch origin main
    git switch --detach FETCH_HEAD
    if ! git diff --quiet "$GITHUB_SHA" HEAD -- release/version.json; then break; fi
    pwsh -NoProfile -File docs/Update-Readme.ps1
    if git diff --quiet -- README.md; then break; fi
    git add README.md
    git -c user.name='github-actions[bot]' -c user.email='41898282+github-actions[bot]@users.noreply.github.com' commit -m "Refresh Whiskey $version release highlights"
    if git push origin HEAD:main; then break; fi
    if [[ "$attempt" == 3 ]]; then exit 1; fi
  done
fi
