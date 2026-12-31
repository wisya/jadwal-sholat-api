#!/usr/bin/env bash
# Run from the parent directory of five clean CI checkouts, after generation.
set -euo pipefail
[[ $# == 0 || ( $# == 1 && $1 == --publish ) ]] || exit 2
[[ ${GITHUB_SHA:-} =~ ^[a-f0-9]{40}$ ]] || exit 2
branch="sync/hijri-$GITHUB_SHA"
summary=${GITHUB_STEP_SUMMARY:-/dev/null}
report() { printf '%s\n' "$*" | tee -a "$summary"; }
if [[ $# == 1 ]]; then
  [[ $(gh api repos/wisya/jadwal-sholat-api/commits/main --jq .sha) == "$GITHUB_SHA" ]] ||
    { echo 'API main advanced. Run the workflow on the latest revision.' >&2; exit 1; }
fi
for target in api web masjid kotlin watchface-garmin; do
  repo="jadwal-sholat-$target"
  (
    cd "$repo"
    case "$target" in
      api) files=(internal/service/calendar.go) ;;
      web) files=(js/city-calendar.js sw.js jadwal-sholat imsakiyah sitemap.xml) ;;
      masjid) files=(js/hijri.js sw.js) ;;
      kotlin) files=(app/src/main/java/id/my/ionlinestudio/jadwalsholatindonesia/ui/HijriCalendar.kt) ;;
      watchface-garmin) files=(source/UmmAlQura.mc source/JadwalSholatIndonesia.mc) ;;
    esac
    git add -- "${files[@]}"
    git diff --cached --check
    if [[ -n $(git status --porcelain | grep -v '^M  ' || true) ]]; then
      echo "Unexpected changes in $repo" >&2
      exit 1
    fi
    if git diff --cached --quiet; then
      report "- $repo — tidak berubah"
      exit 0
    fi
    report "- $repo — $(git diff --cached --shortstat)"
    [[ $# == 1 ]] || exit 0
    origin="https://github.com/wisya/$repo.git"
    authgit() { git -c credential.helper='!gh auth git-credential' "$@"; }
    pr=$(gh pr list -R "wisya/$repo" --head "$branch" --base main --state open --json url --jq '.[0].url // empty')
    if [[ -n $pr ]]; then report "  $pr"; exit 0; fi
    remote=$(authgit ls-remote "$origin" "refs/heads/$branch")
    if [[ -z $remote ]]; then
      git -c user.name='github-actions[bot]' -c user.email='41898282+github-actions[bot]@users.noreply.github.com' commit -qm 'fix(calendar): sync Indonesian Hijri dates'
      authgit push "$origin" "HEAD:refs/heads/$branch"
    else
      authgit fetch --depth 1 "$origin" "refs/heads/$branch"
      git diff --cached --quiet FETCH_HEAD -- "${files[@]}" ||
        { echo "Existing branch differs in $repo. Review before retrying." >&2; exit 1; }
    fi
    url=$(gh pr create -R "wisya/$repo" --base main --head "$branch" \
      --title 'fix(calendar): sync Indonesian Hijri dates' \
      --body "Sinkronisasi dari https://github.com/wisya/jadwal-sholat-api/commit/$GITHUB_SHA. Tinjau batas bulan dan pengujian perangkat sebelum rilis.")
    report "  $url"
  )
done
